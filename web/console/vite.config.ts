import { defineConfig, type Plugin } from "vite";
import react from "@vitejs/plugin-react";
import { resolve } from "node:path";

/**
 * Dev proxy target for the GateDock Gateway.
 * Override with GATEDOCK_DEV_BACKEND (e.g. http://127.0.0.1:8080).
 */
function backendTarget(): string {
  return (
    process.env.GATEDOCK_DEV_BACKEND?.trim() || "http://localhost:8080"
  );
}

/** Paths served by the Go Gateway that must reach :8080 during `npm run dev`. */
const PROXY_PATHS = [
  "/api",
  "/apps",
  "/auth", // SAML SP login / metadata / ACS (and aliases)
  "/login",
  "/logged-out",
  "/healthz",
  "/.well-known",
  "/_gatedock",
  "/console",
] as const;

/** Bare specifiers Core Docked Apps (and the production Console) import. */
const REACT_EXTERNALS = [
  "react",
  "react-dom",
  "react-dom/client",
  "react/jsx-runtime",
  "react/jsx-dev-runtime",
  "@gatedock/ui",
];

const IMPORT_MAP = {
  imports: {
    react: "/vendor/react.js",
    "react-dom": "/vendor/react-dom.js",
    "react-dom/client": "/vendor/react-dom-client.js",
    "react/jsx-runtime": "/vendor/jsx-runtime.js",
    "react/jsx-dev-runtime": "/vendor/jsx-dev-runtime.js",
    "@gatedock/ui": "/console/ui/v1/gatedock-ui.js",
  },
};

const VENDOR_ENTRIES: Record<string, string> = {
  "react.js": "/src/vendor/react.ts",
  "react-dom.js": "/src/vendor/react-dom.ts",
  "react-dom-client.js": "/src/vendor/react-dom-client.ts",
  "jsx-runtime.js": "/src/vendor/jsx-runtime.ts",
  "jsx-dev-runtime.js": "/src/vendor/jsx-dev-runtime.ts",
};

/**
 * Serve one React copy to both the Console and mounted Core Docked Apps.
 *
 * Mounted bundles are loaded with native `import()`. Bare imports such as
 * `from "react"` only resolve if the page has an import map. We emit stable
 * `/vendor/*.js` files and point the import map at them.
 */
function reactSingleton(): Plugin {
  return {
    name: "gatedock-react-singleton",
    transformIndexHtml: {
      order: "pre",
      handler(html) {
        const tag = `<script type="importmap">${JSON.stringify(IMPORT_MAP)}</script>`;
        if (html.includes('type="importmap"')) return html;
        return html.replace("<head>", `<head>\n    ${tag}`);
      },
    },
    configureServer(server) {
      server.middlewares.use(async (req, res, next) => {
        const url = req.url?.split("?")[0] ?? "";
        if (!url.startsWith("/vendor/")) {
          next();
          return;
        }
        const file = url.slice("/vendor/".length);
        const entry = VENDOR_ENTRIES[file];
        if (!entry) {
          next();
          return;
        }
        try {
          const result = await server.transformRequest(entry);
          if (!result) {
            next();
            return;
          }
          res.setHeader("Content-Type", "text/javascript; charset=utf-8");
          res.end(result.code);
        } catch (err) {
          next(err);
        }
      });
    },
  };
}

/** Dev resolves @gatedock/ui from source so a fresh clone does not need web/ui/dist. */
const uiSource = resolve(__dirname, "../ui/src/index.ts");

export default defineConfig(({ command }) => {
  const isServe = command === "serve";

  return {
    plugins: [react(), reactSingleton()],
    base: "/",
    resolve: isServe
      ? {
          conditions: ["development", "source", "module", "browser", "import"],
          alias: {
            "@gatedock/ui": uiSource,
          },
          dedupe: ["react", "react-dom"],
        }
      : undefined,
    server: {
      port: 5173,
      strictPort: true,
      fs: {
        allow: [resolve(__dirname, "..")],
      },
      proxy: Object.fromEntries(
        PROXY_PATHS.map((path) => [
          path,
          {
            target: backendTarget(),
            changeOrigin: true,
          },
        ]),
      ),
    },
    build: {
      outDir: "dist",
      emptyOutDir: true,
      rollupOptions: {
        input: {
          index: resolve(__dirname, "index.html"),
          react: resolve(__dirname, "src/vendor/react.ts"),
          "react-dom": resolve(__dirname, "src/vendor/react-dom.ts"),
          "react-dom-client": resolve(__dirname, "src/vendor/react-dom-client.ts"),
          "jsx-runtime": resolve(__dirname, "src/vendor/jsx-runtime.ts"),
          "jsx-dev-runtime": resolve(__dirname, "src/vendor/jsx-dev-runtime.ts"),
        },
        // Production Console JS keeps `import "react"` so it uses the same
        // singleton as Core Docked Apps. Vendor entries themselves bundle React.
        external: isServe
          ? []
          : (id, importer) => {
              if (importer && importer.replace(/\\/g, "/").includes("/src/vendor/")) {
                return false;
              }
              return REACT_EXTERNALS.includes(id);
            },
        // Keep `export` statements on /vendor/*.js so import maps can load them.
        preserveEntrySignatures: "strict",
        output: {
          entryFileNames: (chunk) =>
            chunk.name === "index" ? "assets/[name]-[hash].js" : "vendor/[name].js",
          chunkFileNames: "assets/[name]-[hash].js",
          assetFileNames: "assets/[name]-[hash][extname]",
        },
      },
    },
  };
});
