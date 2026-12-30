import { spawnSync } from "node:child_process";
import { cpSync, mkdirSync, readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = dirname(fileURLToPath(import.meta.url));
const pkgRoot = resolve(root, "..");
const pkg = JSON.parse(readFileSync(resolve(pkgRoot, "package.json"), "utf8"));
const version = pkg.version;

const packed = spawnSync("npm", ["pack", "--pack-destination", resolve(pkgRoot, "dist")], {
  cwd: pkgRoot,
  stdio: "inherit",
});
if (packed.status !== 0) {
  process.exit(packed.status ?? 1);
}

const runtimeDir = resolve(pkgRoot, "../../internal/core/ui/runtime");
mkdirSync(runtimeDir, { recursive: true });
cpSync(resolve(pkgRoot, "dist/gatedock-ui.js"), resolve(runtimeDir, "gatedock-ui.js"));
cpSync(
  resolve(pkgRoot, `dist/gatedock-ui-${version}.tgz`),
  resolve(runtimeDir, `gatedock-ui-${version}.tgz`),
);
