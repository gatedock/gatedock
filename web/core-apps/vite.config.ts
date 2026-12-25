import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { resolve } from "node:path";

/**
 * Each Core Docked App is built as its own library-mode ESM bundle.
 * `CORE_APP` selects which entry to compile (see build.mjs).
 *
 * React is marked external so the Console import map can supply one shared
 * copy. Shared UI components are bundled into each app file so GateDock can
 * serve a single module URL per app (`/apps/<id>/ui/<id>.js`).
 */
const APPS = ["iam", "inventory", "audit", "apidocs"] as const;
type CoreApp = (typeof APPS)[number];

function selectedApp(): CoreApp {
  const raw = (process.env.CORE_APP || "iam").trim();
  if ((APPS as readonly string[]).includes(raw)) {
    return raw as CoreApp;
  }
  throw new Error(`Unknown CORE_APP ${raw}; expected ${APPS.join(", ")}`);
}

export default defineConfig(() => {
  const app = selectedApp();
  const first = app === "iam";

  return {
    plugins: [react()],
    define: {
      "process.env.NODE_ENV": JSON.stringify("production"),
    },
    build: {
      outDir: "dist",
      emptyOutDir: first,
      // Keep names readable: these bundles are a React learning reference.
      minify: false,
      lib: {
        entry: resolve(__dirname, `src/${app}/entry.tsx`),
        formats: ["es"],
        fileName: () => `ui/${app}.js`,
      },
      rollupOptions: {
        external: [
          "react",
          "react-dom",
          "react-dom/client",
          "react/jsx-runtime",
          "react/jsx-dev-runtime",
        ],
      },
    },
  };
});
