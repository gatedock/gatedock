/// <reference types="vite/client" />

declare module "*.css?inline" {
  const css: string;
  export default css;
}

declare module "/@react-refresh" {
  export function injectIntoGlobalHook(globalObject: Window): void;
}

interface Window {
  $RefreshReg$?: (type: unknown, id: string) => void;
  $RefreshSig$?: () => (type: unknown) => unknown;
}
