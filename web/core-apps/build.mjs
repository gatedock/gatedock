// Build one mounted ESM bundle per Core Docked App.
// Each bundle is self-contained except for React and @gatedock/ui, which the Console shares.
import { spawnSync } from "node:child_process";
import { cpSync, mkdirSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = dirname(fileURLToPath(import.meta.url));
const apps = ["iam", "inventory", "audit", "apidocs"];

for (const app of apps) {
  const result = spawnSync("npx", ["vite", "build"], {
    cwd: root,
    stdio: "inherit",
    env: { ...process.env, CORE_APP: app },
  });
  if (result.status !== 0) {
    process.exit(result.status ?? 1);
  }
}

// Copy bundles next to the Go package so `go:embed` can pick them up.
const embedDir = resolve(root, "../../internal/core/ui");
mkdirSync(embedDir, { recursive: true });
for (const app of apps) {
  cpSync(resolve(root, `dist/ui/${app}.js`), resolve(embedDir, `${app}.js`));
}
