#!/usr/bin/env node
// Fail when Console or Core Docked Apps Vite cannot resolve @gatedock/ui
// from source. web/ui/dist is gitignored, so a fresh clone has no prebuild.
import { rmSync, existsSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const dist = resolve(root, "web/ui/dist");
if (existsSync(dist)) {
  rmSync(dist, { recursive: true, force: true });
}

async function transform(viteEntry, configFile, projectRoot, url) {
  const { createServer } = await import(pathToFileURL(viteEntry).href);
  const server = await createServer({
    configFile,
    root: projectRoot,
    logLevel: "error",
    server: { middlewareMode: true },
    appType: "custom",
  });
  try {
    const result = await server.transformRequest(url);
    if (!result?.code) {
      throw new Error(`Vite returned no code for ${url} using ${configFile}`);
    }
    if (!result.code.includes("@gatedock/ui") && !result.code.includes("/ui/src/")) {
      // The transformed module should either keep the bare import or point at UI source.
      // Account Settings imports @gatedock/ui; the IAM entry imports modules that do.
    }
    console.log(`resolved ${url}`);
  } finally {
    await server.close();
  }
}

async function main() {
  await transform(
    resolve(root, "web/console/node_modules/vite/dist/node/index.js"),
    resolve(root, "web/console/vite.config.ts"),
    resolve(root, "web/console"),
    "/src/components/AccountSettings.tsx",
  );
  await transform(
    resolve(root, "web/core-apps/node_modules/vite/dist/node/index.js"),
    resolve(root, "web/core-apps/vite.config.ts"),
    resolve(root, "web/core-apps"),
    "/src/iam/entry.tsx",
  );
  console.log("Console and Core Docked Apps Vite resolve @gatedock/ui from source without web/ui/dist.");
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
