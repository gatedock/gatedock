import assert from "node:assert/strict";
import test from "node:test";
import { createPreferencesHelper, preferenceURL } from "./src/preferences.ts";

test("preference helper defaults requests to the calling app namespace", async () => {
  assert.equal(preferenceURL("fixture-mounted", "theme"), "/api/me/preferences/fixture-mounted/theme");
  assert.throws(() => preferenceURL("bad ns", "theme"));
  assert.throws(() => preferenceURL("fixture-mounted", "bad key"));

  const calls: Array<{ url: string; method: string; body?: string }> = [];
  const original = globalThis.fetch;
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input);
    const method = (init?.method || "GET").toUpperCase();
    calls.push({ url, method, body: typeof init?.body === "string" ? init.body : undefined });
    if (method === "GET") {
      return new Response(JSON.stringify({ namespace: "iam", key: "density", value: "compact" }), { status: 200 });
    }
    if (method === "PUT") {
      return new Response(JSON.stringify({ namespace: "iam", key: "density", value: "comfortable" }), { status: 200 });
    }
    return new Response(null, { status: 204 });
  }) as typeof fetch;

  try {
    const prefs = createPreferencesHelper("iam");
    assert.equal(await prefs.get("density"), "compact");
    assert.equal(await prefs.set("density", "comfortable"), "comfortable");
    await prefs.delete("density");
  } finally {
    globalThis.fetch = original;
  }

  assert.deepEqual(
    calls.map((c) => `${c.method} ${c.url}`),
    [
      "GET /api/me/preferences/iam/density",
      "PUT /api/me/preferences/iam/density",
      "DELETE /api/me/preferences/iam/density",
    ],
  );
  assert.equal(calls[1]?.body, JSON.stringify("comfortable"));
});
