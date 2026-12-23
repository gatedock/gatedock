import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { resolve } from "node:path";

/**
 * Production: library-mode ESM bundle at dist/ui/calc-react.js (federated mount).
 * Dev (`vite`): serve source with HMR. Point GateDock discovery at an absolute
 * entry (see GATEDOCK_FEDERATED_ENTRY on the calc-react Go server) so the Console
 * loads http://localhost:5174/src/gatedock-entry.tsx directly — Vite can then
 * HMR that graph. Relative /ui/calc-react.js through the Gateway cannot HMR
 * without rewriting every absolute Vite asset URL under /apps/<id>/.
 */
export default defineConfig(({ command }) => {
  const isServe = command === "serve";

  return {
    plugins: [react()],
    // Library mode does not replace process.env.NODE_ENV by default; without this,
    // React's production bundle throws ReferenceError: process is not defined.
    define: {
      "process.env.NODE_ENV": JSON.stringify(
        isServe ? "development" : "production",
      ),
    },
    server: isServe
      ? {
          port: Number(process.env.GATEDOCK_CALC_REACT_PORT || 5174),
          strictPort: true,
          // Console on :5173 dynamic-imports this origin for federated live reload.
          cors: true,
        }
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
