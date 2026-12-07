import test from "node:test";
import assert from "node:assert/strict";

const url = "http://localhost/api/events";

const pattern = /^(c-[a-f0-9]{32}|[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12})$/;

async function request(incoming) {
    const headers = incoming === undefined
        ? {}
        : { "X-Correlation": incoming };

    const response = await fetch(url, { headers });

    assert.equal(response.status, 200);

    const id = response.headers.get("X-Correlation");

    assert.ok(id, "Missing correlation header");
    assert.match(id, pattern);

    await response.arrayBuffer();

    return id;
}

test("Gateway generates a missing correlation ID", async () => {
    const first = await request();
    const second = await request();

    assert.notEqual(first, second);
});

test("Gateway preserves a valid correlation ID", async () => {
    const incoming = "550e8400-e29b-41d4-a716-446655440000";

    assert.equal(await request(incoming), incoming);
});

test("Invalid correlation ID is replaced", async () => {
    const incoming = "invalid-correlation";

    assert.notEqual(await request(incoming), incoming);
});
