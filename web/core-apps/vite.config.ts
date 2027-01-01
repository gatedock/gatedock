import { defineConfig, type Plugin } from "vite";
import react from "@vitejs/plugin-react";
import { resolve } from "node:path";

/**
 * Production: each Core Docked App is a library-mode ESM bundle.
 * `CORE_APP` selects which entry to compile (see build.mjs).
 *
 * React and `@gatedock/ui` are marked external so the Console import map can
 * supply one shared copy. Lucide icons are imported by name and bundled with
 * the app; they call the shared React copy. GateDock serves a single module
 * URL per app (`/apps/<id>/ui/<id>.js`).
 *
 * Dev (`vite`): serve source with HMR on :5175. GateDock advertises absolute
 * entries when GATEDOCK_CORE_APPS_DEV_URL is set (see scripts/dev.sh) so the
 * Console loads http://localhost:5175/src/<id>/entry.tsx directly — Vite can
 * then HMR that graph. Relative /ui/<id>.js through the Gateway cannot HMR
 * without rewriting every absolute Vite asset URL under /apps/<id>/.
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

function coreAppsPort(): number {
  return Number(process.env.GATEDOCK_CORE_APPS_PORT || 5175);
}

/** Inject the :5175 Fast Refresh preamble before mounted entries load. */
function refreshPreamble(): Plugin {
  return {
    name: "gatedock-refresh-preamble",
    enforce: "pre",
    transform(code, id) {
      const file = id.split("?")[0]?.replace(/\\/g, "/") ?? "";
      if (!file.endsWith("/src/gatedock.tsx")) return;
      return {
        code: `import "/src/refresh-preamble.ts";\n${code}`,
        map: null,
      };
    },
  };
}

/** Cross-origin HMR: Console (:5173) imports modules from this origin. */
function mountedDevServer(port: number) {
  const origin = `http://localhost:${port}`;
  return {
    port,
    strictPort: true,
    cors: true,
    origin,
    hmr: {
      protocol: "ws" as const,
      host: "localhost",
      port,
      clientPort: port,
    },
  };
}

export default defineConfig(({ command }) => {
  const isServe = command === "serve";

  if (isServe) {
    return {
      plugins: [refreshPreamble(), react()],
      define: {
        "process.env.NODE_ENV": JSON.stringify("development"),
      },
      server: mountedDevServer(coreAppsPort()),
      resolve: {
        conditions: ["development", "source", "module", "browser", "import"],
        alias: {
          "@gatedock/ui": resolve(__dirname, "../ui/src/index.ts"),
        },
        dedupe: ["react", "react-dom"],
      },
      optimizeDeps: {
        entries: APPS.map((app) => `src/${app}/entry.tsx`),
      },
    };
  }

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
          "@gatedock/ui",
        ],
      },
    },
  };
});
