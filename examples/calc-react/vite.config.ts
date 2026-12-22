import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { resolve } from "node:path";

// ESM bundle for Console federated mount (exports mount / unmount).
export default defineConfig({
  plugins: [react()],
  // Library mode does not replace process.env.NODE_ENV by default; without this,
  // React's production bundle throws ReferenceError: process is not defined.
  define: {
    "process.env.NODE_ENV": JSON.stringify("production"),
  },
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
});

