import assert from "node:assert/strict";
import { test } from "node:test";
import {
  displayMetadataDocument,
  rewriteCoreOriginURL,
} from "./src/inventory/rewriteCoreMetadata.ts";

test("rewriteCoreOriginURL maps the Vite HMR module URL to core://", () => {
  assert.equal(
    rewriteCoreOriginURL("http://localhost:5175/src/apidocs/entry.tsx"),
    "core://apidocs/entry.tsx",
  );
  assert.equal(
    rewriteCoreOriginURL("http://127.0.0.1:5175/src/iam/entry.tsx"),
    "core://iam/entry.tsx",
  );
});

test("rewriteCoreOriginURL maps the embedded bundle path to the same core:// URL", () => {
  assert.equal(rewriteCoreOriginURL("/ui/apidocs.js"), "core://apidocs/entry.tsx");
  assert.equal(rewriteCoreOriginURL("/src/apidocs/entry.tsx"), "core://apidocs/entry.tsx");
});

test("rewriteCoreOriginURL leaves non-URL strings unchanged", () => {
  assert.equal(rewriteCoreOriginURL("/Routes/iam"), "/Routes/iam");
  assert.equal(rewriteCoreOriginURL("API Docs"), "API Docs");
  assert.equal(rewriteCoreOriginURL("core://apidocs/entry.tsx"), "core://apidocs/entry.tsx");
});

test("displayMetadataDocument rewrites every URL-valued field for Core Docked Apps", () => {
  const stored = {
    name: "API Docs",
    defaultScriptModule: "http://localhost:5175/src/apidocs/entry.tsx",
    navigation: [
      {
        category: "Admin",
        label: "API Docs",
        path: "/",
        scriptModule: "http://localhost:5175/src/apidocs/entry.tsx",
      },
    ],
    permissions: ["/Routes/apidocs"],
    openapi: {
      openapi: "3.0.3",
      servers: [{ url: "http://localhost:8080/apps/apidocs" }],
    },
    mcp_url: "http://localhost:8080/apps/apidocs/mcp",
  };

  assert.deepEqual(displayMetadataDocument(stored, true), {
    name: "API Docs",
    defaultScriptModule: "core://apidocs/entry.tsx",
    navigation: [
      {
        category: "Admin",
        label: "API Docs",
        path: "/",
        scriptModule: "core://apidocs/entry.tsx",
      },
    ],
    permissions: ["/Routes/apidocs"],
    openapi: {
      openapi: "3.0.3",
      servers: [{ url: "core://apps/apidocs" }],
    },
    mcp_url: "core://apps/apidocs/mcp",
  });
});

test("displayMetadataDocument leaves regular Docked Apps unchanged", () => {
  const stored = {
    name: "Wiki",
    defaultScriptModule: "http://localhost:9090/ui/wiki.js",
    navigation: [{ category: "Docs", label: "Home", path: "/", scriptModule: "/ui/wiki.js" }],
  };
  assert.equal(displayMetadataDocument(stored, false), stored);
});

test("displayMetadataDocument maps production core bundles to the HMR display URL", () => {
  const stored = {
    name: "IAM Admin",
    defaultScriptModule: "/ui/iam.js",
    permissions: ["/Routes/iam"],
  };
  assert.deepEqual(displayMetadataDocument(stored, true), {
    name: "IAM Admin",
    defaultScriptModule: "core://iam/entry.tsx",
    permissions: ["/Routes/iam"],
  });
});
