import { ApiError } from "./client";

const BODY_SNIPPET_LENGTH = 300;
const DEFAULT_TIMEOUT_MS = 10_000;
/** Unsampled W3C trace context, so the probe's preflight asks for the same headers as real API calls. */
const PROBE_TRACEPARENT = "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-00";

/**
 * What the browser could observe about one request. `status` is null when no
 * response arrived; `opaque` marks a no-cors response, which proves the server
 * is reachable while hiding its status and body.
 */
export interface RequestOutcome {
  label: string;
  method: string;
  url: string;
  pageOrigin: string;
  status: number | null;
  opaque: boolean;
  contentType: string | null;
  bodySnippet: string | null;
  error: string | null;
  durationMs: number;
}

export type FetchLike = (url: URL, init: RequestInit) => Promise<Response>;

const browserFetch: FetchLike = (url, init) => fetch(url, init);

async function readSnippet(response: Response): Promise<string | null> {
  try {
    const text = (await response.clone().text()).replace(/\s+/g, " ").trim();
    return text ? text.slice(0, BODY_SNIPPET_LENGTH) : null;
  } catch {
    return null;
  }
}

/**
 * Runs a request and records what happened instead of throwing, so a failure
 * can be shown to the person debugging. Bodies of successful responses are
 * never captured (they may carry tokens).
 */
export async function observeRequest(
  label: string,
  url: URL,
  init: RequestInit,
  pageOrigin: string,
  fetchImpl: FetchLike = browserFetch,
  timeoutMs: number = DEFAULT_TIMEOUT_MS,
): Promise<{ outcome: RequestOutcome; response: Response | null }> {
  const base = { label, method: init.method ?? "GET", url: url.toString(), pageOrigin };
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  const startedAt = Date.now();
  try {
    const response = await fetchImpl(url, { ...init, signal: controller.signal });
    const bodySnippet = response.ok ? null : await readSnippet(response);
    const outcome = { ...base, status: response.status, opaque: response.type === "opaque", contentType: response.headers.get("content-type"), bodySnippet, error: null, durationMs: Date.now() - startedAt };
    return { outcome, response };
  } catch (error) {
    const reason = controller.signal.aborted
      ? `timed out after ${timeoutMs} ms`
      : error instanceof Error ? `${error.name}: ${error.message}` : String(error);
    return { outcome: { ...base, status: null, opaque: false, contentType: null, bodySnippet: null, error: reason, durationMs: Date.now() - startedAt }, response: null };
  } finally {
    clearTimeout(timer);
  }
}

export function summarizeOutcome(outcome: RequestOutcome): string {
  if (outcome.opaque) return `${outcome.method} ${outcome.url} → reachable (CORS ignored, so the browser hides status and body)`;
  const result = outcome.status === null
    ? `no response (${outcome.error ?? "unknown error"})`
    : [`HTTP ${outcome.status}`, outcome.contentType ? `(${outcome.contentType})` : "", outcome.bodySnippet ?? ""].filter(Boolean).join(" ");
  return `${outcome.method} ${outcome.url} → ${result}`;
}

function explainMissingResponse(outcome: RequestOutcome, target: URL): string {
  if (outcome.error?.startsWith("timed out")) {
    return `No answer from ${target.origin} in time — a firewall is dropping the connection or the port is not published on this machine.`;
  }
  if (target.origin === outcome.pageOrigin) {
    return `Nothing answered at ${target.origin} (connection refused or reset).`;
  }
  return `No readable response from ${target.origin}. Either nothing is listening there, or it did not allow this page's origin (${outcome.pageOrigin}) — the browser reports a CORS block and a refused connection the same way. For the gateway, allowed origins are the cors plugin's list in gateway/kong.yml.`;
}

/** Maps a failure pattern to its most likely cause in this stack; null when the response speaks for itself. */
export function explainOutcome(outcome: RequestOutcome): string | null {
  const target = new URL(outcome.url);
  if (outcome.status === null) return explainMissingResponse(outcome, target);

  const body = (outcome.bodySnippet ?? "").toLowerCase();
  if (body.startsWith("<!doctype html") || body.startsWith("<html")) {
    return "An HTML page answered instead of the API — this URL reaches a web server (the shell's nginx or another program on that port), not Kong. Check gatewayUrl in /config.json.";
  }
  if (outcome.status === 404 && body.includes("no route matched")) {
    return "Kong answered but has no route for this path — the gateway URL is probably missing its /api prefix, or Kong is running a different kong.yml.";
  }
  if (outcome.status === 404 && body.includes("route not found") && target.pathname.endsWith("/auth/dev-login")) {
    return "user-service answered: developer login is switched off. ALLOW_DEV_LOGIN must be exactly \"true\" in the user-service container (check .env, then docker compose up -d user-service).";
  }
  if (outcome.status === 404 && body.startsWith("404 page not found")) {
    return "A Go service answered but has no handler for this method and path — look for a doubled or missing prefix in the gateway URL, or an outdated service image.";
  }
  if (outcome.status === 405) {
    return "The server refuses this method here — typical when the request reaches a static web server instead of Kong. Check gatewayUrl in /config.json.";
  }
  if (outcome.status === 502 || outcome.status === 503 || outcome.status === 504) {
    return "The gateway answered but the service behind it did not — run docker compose ps -a and look for a stopped or restarting container.";
  }
  return null;
}

export class RequestFailure extends Error {
  constructor(public readonly outcome: RequestOutcome) {
    super(summarizeOutcome(outcome));
    this.name = "RequestFailure";
  }
}

export interface FailureDetail {
  summary: string;
  hint: string | null;
}

export function describeFailure(error: unknown): FailureDetail {
  if (error instanceof RequestFailure) {
    return { summary: error.message, hint: explainOutcome(error.outcome) };
  }
  if (error instanceof ApiError) {
    return { summary: error.status === 0 ? `No response — ${error.message}` : `HTTP ${error.status} — ${error.message}`, hint: null };
  }
  return { summary: error instanceof Error ? error.message : String(error), hint: null };
}

type CheckId = "config" | "gateway-reach" | "gateway-get" | "gateway-preflight" | "remote";

export interface DiagnosticCheck {
  id: CheckId;
  label: string;
  url: URL;
  init: RequestInit;
  expectedStatus: readonly number[] | "any";
}

export interface CheckResult {
  id: CheckId;
  outcome: RequestOutcome;
  passed: boolean;
  hint: string | null;
}

export interface CheckContext {
  pageOrigin: string;
  gatewayUrl: string;
  remotes: Readonly<Record<string, string>>;
}

/** The requests the shell depends on to sign in and load its micro frontends. */
export function buildChecks({ pageOrigin, gatewayUrl, remotes }: CheckContext): DiagnosticCheck[] {
  const gateway = new URL(gatewayUrl, pageOrigin).href.replace(/\/+$/, "");
  return [
    { id: "config", label: "Runtime config", url: new URL("/config.json", pageOrigin), init: { cache: "no-store" }, expectedStatus: [200] },
    {
      id: "gateway-reach", label: "Gateway reachable (CORS ignored)", url: new URL(`${gateway}/auth/me`),
      init: { method: "GET", mode: "no-cors", cache: "no-store" }, expectedStatus: "any",
    },
    {
      id: "gateway-get", label: "Gateway to user-service (plain GET)", url: new URL(`${gateway}/auth/me`),
      init: { method: "GET", credentials: "include" }, expectedStatus: [401],
    },
    {
      id: "gateway-preflight", label: "Developer login endpoint (POST with CORS preflight)", url: new URL(`${gateway}/auth/dev-login`),
      init: { method: "POST", headers: { "Content-Type": "application/json", traceparent: PROBE_TRACEPARENT }, body: "{}" }, expectedStatus: [400],
    },
    ...Object.entries(remotes).map(([name, entry]): DiagnosticCheck => ({
      id: "remote", label: `Remote ${name}`, url: new URL(entry, pageOrigin), init: { cache: "no-store" }, expectedStatus: [200],
    })),
  ];
}

export async function runChecks(checks: readonly DiagnosticCheck[], pageOrigin: string, fetchImpl: FetchLike = browserFetch): Promise<CheckResult[]> {
  const results: CheckResult[] = [];
  for (const check of checks) {
    const { outcome } = await observeRequest(check.label, check.url, check.init, pageOrigin, fetchImpl);
    const passed = outcome.status !== null && (check.expectedStatus === "any" || check.expectedStatus.includes(outcome.status));
    results.push({ id: check.id, outcome, passed, hint: passed ? null : explainOutcome(outcome) });
  }
  return results;
}

/** Combines the gateway probes into one diagnosis; a single probe cannot tell a CORS block from a dead port. */
function conclude(results: readonly CheckResult[]): string | null {
  const find = (id: CheckId) => results.find((result) => result.id === id)?.outcome;
  const reach = find("gateway-reach");
  const plainGet = find("gateway-get");
  const preflighted = find("gateway-preflight");
  if (!reach || !plainGet || !preflighted) return null;

  const gatewayOrigin = new URL(reach.url).origin;
  if (reach.status === null) {
    return `nothing answers at ${gatewayOrigin}, even with CORS ignored — Kong is not running or not published on that port, a firewall blocks it, or gatewayUrl in /config.json points at the wrong address.`;
  }
  if (plainGet.status === null) {
    return `${gatewayOrigin} is reachable but does not share responses with this page's origin (${plainGet.pageOrigin}). Either Kong's cors plugin rejects that origin (gateway/kong.yml, then recreate kong), or the program answering on that port is not Kong. Opening the app at ${gatewayOrigin}/ avoids CORS.`;
  }
  if (preflighted.status === null) {
    return "the gateway accepts this page for a plain GET, but the browser rejected the CORS preflight of the POST. Kong is not answering OPTIONS itself, or does not allow the Content-Type/traceparent headers — it is running a stale or different kong.yml (docker compose up -d --force-recreate kong).";
  }
  return null;
}

export function formatReport(environment: ReadonlyArray<readonly [string, string]>, results: readonly CheckResult[]): string {
  const conclusion = conclude(results);
  // The conclusion replaces the per-probe guesses for the gateway, which cannot tell a CORS block from a dead port.
  const hintFor = (result: CheckResult) => (conclusion && result.id.startsWith("gateway-") ? null : result.hint);
  return [
    "Campus Pulse connection report",
    ...environment.map(([key, value]) => `${key}: ${value}`),
    "",
    ...results.flatMap((result) => {
      const hint = hintFor(result);
      return [
        `[${result.passed ? "PASS" : "FAIL"}] ${result.outcome.label} — ${summarizeOutcome(result.outcome)} [${result.outcome.durationMs} ms]`,
        ...(hint ? [`       hint: ${hint}`] : []),
      ];
    }),
    ...(conclusion ? ["", `conclusion: ${conclusion}`] : []),
  ].join("\n");
}
