import assert from "node:assert/strict";
import { test } from "node:test";
import { MAX_SLUG_LEN, SLUG_ERROR, validateAppId, validateSlug } from "./src/slug.ts";

test("accepts machine slugs", () => {
  const ok63 = `a${"b".repeat(MAX_SLUG_LEN - 1)}`;
  for (const value of ["a", "wiki", "rc-east", "object-store", "a.b", "a1", ok63]) {
    assert.equal(validateSlug(value), null, value);
  }
});

test("rejects invalid slugs with a short reason", () => {
  const tooLong = `a${"b".repeat(MAX_SLUG_LEN)}`;
  assert.equal(validateSlug(""), null);
  assert.equal(validateSlug("Wiki"), SLUG_ERROR.uppercase);
  assert.equal(validateSlug("wiki:admin"), SLUG_ERROR.colon);
  assert.equal(validateSlug("wiki..east"), SLUG_ERROR.doubled);
  assert.equal(validateSlug("wiki--east"), SLUG_ERROR.doubled);
  assert.equal(validateSlug(".wiki"), SLUG_ERROR.start);
  assert.equal(validateSlug("-wiki"), SLUG_ERROR.start);
  assert.equal(validateSlug("wiki."), SLUG_ERROR.edge);
  assert.equal(validateSlug("wiki-"), SLUG_ERROR.edge);
  assert.equal(validateSlug("1wiki"), SLUG_ERROR.start);
  assert.equal(validateSlug("wiki_east"), SLUG_ERROR.slug);
  assert.equal(validateSlug(tooLong), SLUG_ERROR.tooLong);
});

test("app IDs reject reserved names", () => {
  assert.equal(validateAppId("iam"), SLUG_ERROR.reserved);
  assert.equal(validateAppId("mcp"), SLUG_ERROR.reserved);
  assert.equal(validateAppId("wiki"), null);
});
