import assert from "node:assert/strict";
import { test } from "node:test";
import { prettyJSON, tokenizeJSON } from "./src/inventory/highlightJSON.ts";

test("prettyJSON indents with two spaces", () => {
  assert.equal(prettyJSON({ name: "Wiki", ok: true }), '{\n  "name": "Wiki",\n  "ok": true\n}');
});

test("tokenizeJSON marks keys, strings, numbers, and literals", () => {
  const tokens = tokenizeJSON(prettyJSON({ name: "Wiki", count: 2, ok: true, extra: null }));
  const kinds = tokens.filter((token) => token.kind !== "space" && token.kind !== "punct");
  assert.deepEqual(
    kinds.map((token) => [token.kind, token.text]),
    [
      ["key", '"name"'],
      ["string", '"Wiki"'],
      ["key", '"count"'],
      ["number", "2"],
      ["key", '"ok"'],
      ["literal", "true"],
      ["key", '"extra"'],
      ["literal", "null"],
    ],
  );
});

test("tokenizeJSON keeps escaped quotes inside strings", () => {
  const tokens = tokenizeJSON('{"note":"say \\"hi\\""}');
  const value = tokens.find((token) => token.kind === "string");
  assert.equal(value?.text, '"say \\"hi\\""');
});
