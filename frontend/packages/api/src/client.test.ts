import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

// jsdom-free tests: stub fetch and window/localStorage minimally
const fetchMock = vi.fn();
const dispatchEventMock = vi.fn();
vi.stubGlobal("fetch", fetchMock);

const localStore = new Map<string, string>();
vi.stubGlobal("window", {
  location: { origin: "http://localhost:5000" },
  dispatchEvent: dispatchEventMock,
  localStorage: {
    getItem: (k: string) => localStore.get(k) ?? null,
    setItem: (k: string, v: string) => void localStore.set(k, v),
    removeItem: (k: string) => void localStore.delete(k),
  },
});

const { apiFetch, apiAssetUrl, ApiError, setAuthToken, getAuthToken } = await import("./client");
const { resetConfigForTests } = await import("./config");

describe("apiFetch", () => {
  beforeEach(() => {
    fetchMock.mockReset();
    dispatchEventMock.mockReset();
    localStore.clear();
    resetConfigForTests();
  });
  afterEach(() => vi.restoreAllMocks());

  it("builds URLs against the gateway root with query params, skipping empty values", async () => {
    fetchMock.mockResolvedValueOnce(new Response(JSON.stringify([]), { status: 200 }));
    await apiFetch("/events", { query: { q: "sparql", category: undefined } });
    const url = fetchMock.mock.calls[0][0] as URL;
    expect(url.toString()).toBe("http://localhost:5000/api/events?q=sparql");
  });

  it("resolves API asset paths against the gateway instead of the MFE origin", () => {
    expect(apiAssetUrl("/api/events/e1/cover")).toBe("http://localhost:5000/api/events/e1/cover");
  });

  it("attaches the bearer token when a session exists", async () => {
    setAuthToken("dev-token-student-1");
    fetchMock.mockResolvedValueOnce(new Response(JSON.stringify({}), { status: 200 }));
    await apiFetch("/tickets");
    expect((fetchMock.mock.calls[0][1] as RequestInit).headers).toMatchObject({ Authorization: "Bearer dev-token-student-1" });
    expect(getAuthToken()).toBe("dev-token-student-1");
  });

  it("sends JSON bodies with a content-type header", async () => {
    fetchMock.mockResolvedValueOnce(new Response(JSON.stringify({ bookingRef: "CP-1" }), { status: 201 }));
    await apiFetch("/events/e1/register", { method: "POST", body: {} });
    expect((fetchMock.mock.calls[0][1] as RequestInit).headers).toMatchObject({ "Content-Type": "application/json" });
  });

  it("sends multipart bodies without overriding the browser boundary", async () => {
    fetchMock.mockResolvedValueOnce(new Response(JSON.stringify({ coverUrl: "/api/events/e1/cover" }), { status: 200 }));
    const body = new FormData();
    body.append("altText", "Workshop attendees");
    await apiFetch("/organiser/events/e1/cover", { method: "POST", body });
    const request = fetchMock.mock.calls[0][1] as RequestInit;
    expect(request.body).toBe(body);
    expect(request.headers).not.toHaveProperty("Content-Type");
  });

  it("normalizes API error messages from the body", async () => {
    fetchMock.mockResolvedValueOnce(new Response(JSON.stringify({ message: "Already registered" }), { status: 409 }));
    await expect(apiFetch("/events/e1/register", { method: "POST" })).rejects.toMatchObject({ status: 409, message: "Already registered" });
  });

  it("falls back to a status-based message for non-JSON errors", async () => {
    fetchMock.mockResolvedValueOnce(new Response("bad gateway", { status: 502 }));
    await expect(apiFetch("/events")).rejects.toMatchObject({ status: 502, message: "Request failed (502)" });
  });

  it("maps network failures to a friendly ApiError(0)", async () => {
    fetchMock.mockRejectedValueOnce(new TypeError("fetch failed"));
    await expect(apiFetch("/events")).rejects.toMatchObject({ status: 0, message: expect.stringContaining("Network error") });
  });

  it("returns undefined for 204 responses", async () => {
    fetchMock.mockResolvedValueOnce(new Response(null, { status: 204 }));
    await expect(apiFetch("/events/e1", { method: "DELETE" })).resolves.toBeUndefined();
  });

  it("is an ApiError instance", async () => {
    fetchMock.mockResolvedValueOnce(new Response(JSON.stringify({ message: "x" }), { status: 500 }));
    await expect(apiFetch("/events")).rejects.toBeInstanceOf(ApiError);
  });

    it("clears the session on an authenticated 401", async () => {
    setAuthToken("expired-token");

    fetchMock.mockResolvedValueOnce(
      new Response("Unauthorized", { status: 401 }),
    );

    await expect(apiFetch("/tickets")).rejects.toMatchObject({
      status: 401,
    });

    expect(getAuthToken()).toBeNull();
    expect(dispatchEventMock).toHaveBeenCalledTimes(1);
    expect(dispatchEventMock.mock.calls[0][0].type).toBe(
      "cp:session-expired",
    );
  });

  it("preserves the session on a 403", async () => {
    setAuthToken("valid-token");

    fetchMock.mockResolvedValueOnce(
      new Response("Forbidden", { status: 403 }),
    );

    await expect(apiFetch("/organiser/events")).rejects.toMatchObject({
      status: 403,
    });

    expect(getAuthToken()).toBe("valid-token");
    expect(dispatchEventMock).not.toHaveBeenCalled();
  });

  it("does not emit a session event for an unauthenticated 401", async () => {
    fetchMock.mockResolvedValueOnce(
      new Response("Unauthorized", { status: 401 }),
    );

    await expect(apiFetch("/tickets")).rejects.toMatchObject({
      status: 401,
    });

    expect(getAuthToken()).toBeNull();
    expect(dispatchEventMock).not.toHaveBeenCalled();
  });

  it("preserves a new session when an old request returns 401", async () => {
    setAuthToken("old-token");

    fetchMock.mockImplementationOnce(async () => {
      setAuthToken("new-token");
      return new Response("Unauthorized", { status: 401 });
    });

    await expect(apiFetch("/tickets")).rejects.toMatchObject({
      status: 401,
    });

    expect(getAuthToken()).toBe("new-token");
    expect(dispatchEventMock).not.toHaveBeenCalled();
  });
});


describe("request cancellation", () => {
  it("forwards AbortSignal and preserves cancellation errors", async () => {
    const controller = new AbortController();
    const abortError = new DOMException("Aborted", "AbortError");

    fetchMock.mockImplementationOnce((_url, options: RequestInit) =>
      new Promise((_resolve, reject) => {
        options.signal?.addEventListener(
          "abort",
          () => reject(abortError),
          { once: true },
        );
      }),
    );

    const request = apiFetch("/events", {
      signal: controller.signal,
    });

    const assertion = expect(request).rejects.toBe(abortError);

    controller.abort();

    await assertion;

    expect(fetchMock.mock.calls.at(-1)?.[1].signal)
      .toBe(controller.signal);
  });
});
