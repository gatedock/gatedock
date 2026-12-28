import { defineConfig, type Plugin } from "vite";
import react from "@vitejs/plugin-react";
import { resolve } from "node:path";

/** Inject the :5174 Fast Refresh preamble before the mounted entry loads. */
function refreshPreamble(): Plugin {
  return {
    name: "gatedock-refresh-preamble",
    enforce: "pre",
    transform(code, id) {
      const file = id.split("?")[0]?.replace(/\\/g, "/") ?? "";
      if (!file.endsWith("/src/gatedock-entry.tsx")) return;
      return {
        code: `import "/src/refresh-preamble.ts";\n${code}`,
        map: null,
      };
    },
  };
}

/**
 * Production: library-mode ESM bundle at dist/ui/calc-react.js (mounted UI Mode).
 * Dev (`vite`): serve source with HMR. Point GateDock discovery at an absolute
 * entry (see GATEDOCK_MOUNTED_ENTRY on the calc-react Go server) so the Console
 * loads http://localhost:5174/src/gatedock-entry.tsx directly — Vite can then
 * HMR that graph. Relative /ui/calc-react.js through the Gateway cannot HMR
 * without rewriting every absolute Vite asset URL under /apps/<id>/.
 */
export default defineConfig(({ command }) => {
  const isServe = command === "serve";

  return {
    plugins: isServe ? [refreshPreamble(), react()] : [react()],
    // Library mode does not replace process.env.NODE_ENV by default; without this,
    // React's production bundle throws ReferenceError: process is not defined.
    define: {
      "process.env.NODE_ENV": JSON.stringify(
        isServe ? "development" : "production",
      ),
    },
    server: isServe
      ? (() => {
          const port = Number(process.env.GATEDOCK_CALC_REACT_PORT || 5174);
          // Console on :5173 dynamic-imports this origin for mounted live reload.
          // Pin origin + HMR websocket to this server so the client does not
          // follow the Console page host (:5173).
          return {
            port,
            strictPort: true,
            cors: true,
            origin: `http://localhost:${port}`,
            hmr: {
              protocol: "ws" as const,
              host: "localhost",
              port,
              clientPort: port,
            },
          };
        })()
      : undefined,
    build: {
      outDir: "dist",
      emptyOutDir: true,
      lib: {
        entry: resolve(__dirname, "src/gatedock-entry.tsx"),
        formats: ["es"],
        fileName: () => "ui/calc-react.js",
      },
      rollupOptions: {
        // Bundle React into the Docked App so it does not share the Console runtime.
        external: [],
      },
    },
  };
});
