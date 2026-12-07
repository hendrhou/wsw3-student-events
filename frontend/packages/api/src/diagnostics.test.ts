import { describe, expect, it, vi } from "vitest";
import { ApiError } from "./client";
import {
  RequestFailure,
  buildChecks,
  describeFailure,
  explainOutcome,
  formatReport,
  observeRequest,
  runChecks,
  type RequestOutcome,
} from "./diagnostics";

const PAGE = "http://localhost:3000";
const REMOTES = { eventsMfe: "http://localhost:5001/remoteEntry.js" };

function outcome(overrides: Partial<RequestOutcome>): RequestOutcome {
  return {
    label: "probe", method: "POST", url: "http://localhost/api/auth/dev-login", pageOrigin: PAGE,
    status: null, opaque: false, contentType: null, bodySnippet: null, error: null, durationMs: 1, ...overrides,
  };
}

describe("observeRequest", () => {
  it("records status, content type and body of a failed response and leaves it readable", async () => {
    const fetchImpl = vi.fn().mockResolvedValue(new Response("404 page not found", { status: 404, headers: { "Content-Type": "text/plain" } }));

    const { outcome: observed, response } = await observeRequest("probe", new URL("http://localhost/api/auth/dev-login"), { method: "POST" }, PAGE, fetchImpl);

    expect(observed).toMatchObject({ method: "POST", status: 404, contentType: "text/plain", bodySnippet: "404 page not found", error: null });
    expect(await response?.text()).toBe("404 page not found");
  });

  it("does not capture the body of a successful response", async () => {
    const fetchImpl = vi.fn().mockResolvedValue(new Response(JSON.stringify({ token: "secret" }), { status: 200 }));

    const { outcome: observed } = await observeRequest("probe", new URL("http://localhost/api/auth/dev-login"), { method: "POST" }, PAGE, fetchImpl);

    expect(observed.status).toBe(200);
    expect(observed.bodySnippet).toBeNull();
  });

  it("reports a blocked or refused request instead of throwing", async () => {
    const fetchImpl = vi.fn().mockRejectedValue(new TypeError("Failed to fetch"));

    const { outcome: observed, response } = await observeRequest("probe", new URL("http://localhost/api/auth/me"), {}, PAGE, fetchImpl);

    expect(response).toBeNull();
    expect(observed).toMatchObject({ method: "GET", status: null, error: "TypeError: Failed to fetch" });
  });
});

describe("explainOutcome", () => {
  it.each([
    ["a cross-origin request with no readable response", outcome({ error: "TypeError: Failed to fetch" }), /origin \(http:\/\/localhost:3000\).*CORS/],
    ["a same-origin request with no response", outcome({ url: `${PAGE}/api/auth/me`, error: "TypeError: Failed to fetch" }), /Nothing answered/],
    ["a request that timed out", outcome({ error: "timed out after 10000 ms" }), /firewall/],
    ["dev login switched off in user-service", outcome({ status: 404, bodySnippet: '{"message":"Route not found"}' }), /ALLOW_DEV_LOGIN/],
    ["a path Kong has no route for", outcome({ status: 404, bodySnippet: '{"message":"no Route matched with those values"}' }), /Kong.*no route/],
    ["a Go service without a handler for the path", outcome({ status: 404, bodySnippet: "404 page not found" }), /no handler/],
    ["an HTML page answering instead of the API", outcome({ status: 200, bodySnippet: "<!doctype html><html>" }), /web server/],
    ["a gateway that cannot reach its upstream", outcome({ status: 503, bodySnippet: '{"message":"name resolution failed"}' }), /docker compose ps/],
  ])("explains %s", (_name, observed, expected) => {
    expect(explainOutcome(observed)).toMatch(expected);
  });

  it("has nothing to add for an ordinary application error", () => {
    expect(explainOutcome(outcome({ status: 401, bodySnippet: '{"message":"unknown account"}' }))).toBeNull();
  });
});

describe("describeFailure", () => {
  it("summarises a failed request with its URL, status and body", () => {
    const failure = new RequestFailure(outcome({ status: 404, contentType: "application/json", bodySnippet: '{"message":"Route not found"}' }));

    const { summary, hint } = describeFailure(failure);

    expect(summary).toBe('POST http://localhost/api/auth/dev-login → HTTP 404 (application/json) {"message":"Route not found"}');
    expect(hint).toMatch(/ALLOW_DEV_LOGIN/);
  });

  it("keeps the status of API errors and the message of anything else", () => {
    expect(describeFailure(new ApiError(401, "missing token")).summary).toBe("HTTP 401 — missing token");
    expect(describeFailure(new ApiError(0, "Network error")).summary).toBe("No response — Network error");
    expect(describeFailure(new Error("boom")).summary).toBe("boom");
  });
});

describe("connection checks", () => {
  it("resolves a relative gateway URL against the page and probes every remote", () => {
    const checks = buildChecks({ pageOrigin: PAGE, gatewayUrl: "/api/", remotes: REMOTES });

    expect(checks.map((check) => `${check.init.method ?? "GET"} ${check.url}`)).toEqual([
      "GET http://localhost:3000/config.json",
      "GET http://localhost:3000/api/auth/me",
      "GET http://localhost:3000/api/auth/me",
      "POST http://localhost:3000/api/auth/dev-login",
      "GET http://localhost:5001/remoteEntry.js",
    ]);
  });

  it("passes only the expected statuses and reports failures with a hint", async () => {
    const fetchImpl = vi.fn(async (url: URL) => {
      if (url.pathname === "/config.json") return new Response("{}", { status: 200 });
      if (url.pathname === "/api/auth/me") return new Response('{"message":"missing token"}', { status: 401 });
      if (url.pathname === "/api/auth/dev-login") return new Response('{"message":"Route not found"}', { status: 404, headers: { "Content-Type": "application/json" } });
      throw new TypeError("Failed to fetch");
    });

    const results = await runChecks(buildChecks({ pageOrigin: PAGE, gatewayUrl: "http://localhost/api", remotes: REMOTES }), PAGE, fetchImpl);
    const report = formatReport([["page", PAGE]], results);

    expect(results.map((result) => result.passed)).toEqual([true, true, true, false, false]);
    expect(report).toContain("page: http://localhost:3000");
    expect(report).toContain("[PASS] Gateway to user-service (plain GET) — GET http://localhost/api/auth/me → HTTP 401");
    expect(report).toContain('[FAIL] Developer login endpoint (POST with CORS preflight) — POST http://localhost/api/auth/dev-login → HTTP 404 (application/json) {"message":"Route not found"}');
    expect(report).toMatch(/hint: .*ALLOW_DEV_LOGIN/);
    expect(report).toContain("[FAIL] Remote eventsMfe — GET http://localhost:5001/remoteEntry.js → no response (TypeError: Failed to fetch)");
  });

  const opaqueResponse = { type: "opaque", status: 0, ok: false, headers: new Headers(), clone: () => opaqueResponse, text: async () => "" } as unknown as Response;
  const gatewayChecks = buildChecks({ pageOrigin: PAGE, gatewayUrl: "http://localhost/api", remotes: {} });
  const blocked = () => { throw new TypeError("Failed to fetch"); };

  it.each([
    ["an unreachable gateway when even the no-cors probe fails", (): Response => blocked(), /nothing answers at http:\/\/localhost,/],
    [
      "a rejected origin when the gateway is reachable but its responses are unreadable",
      (url: URL, init: RequestInit): Response => (url.pathname === "/config.json" ? new Response("{}") : init.mode === "no-cors" ? opaqueResponse : blocked()),
      /reachable but does not share responses with this page's origin \(http:\/\/localhost:3000\)/,
    ],
    [
      "a rejected preflight when the plain GET works but the POST gets no response",
      (url: URL, init: RequestInit): Response => (init.method === "POST" ? blocked() : new Response("{}", { status: url.pathname.endsWith("/auth/me") ? 401 : 200 })),
      /rejected the CORS preflight/,
    ],
  ])("concludes %s", async (_name, respond, expected) => {
    const results = await runChecks(gatewayChecks, PAGE, async (url, init) => respond(url, init));

    expect(formatReport([], results)).toMatch(expected);
  });

  it("draws no conclusion when every gateway probe gets an answer", async () => {
    const results = await runChecks(gatewayChecks, PAGE, async () => new Response("{}", { status: 401 }));

    expect(formatReport([], results)).not.toContain("conclusion:");
  });
});
