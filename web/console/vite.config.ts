import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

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
] as const;

export default defineConfig({
  plugins: [react()],
  base: "/",
  server: {
    port: 5173,
    strictPort: true,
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
  },
});
