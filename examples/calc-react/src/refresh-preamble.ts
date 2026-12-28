/**
 * React Fast Refresh preamble for calc-react loaded from this Vite origin.
 * The Console page is served by :5173, so this server's HTML preamble never ran.
 */
// Vite serves this virtual module in dev. tsc does not resolve the absolute path.
// @ts-ignore -- @vitejs/plugin-react runtime
import * as RefreshRuntime from "/@react-refresh";

RefreshRuntime.injectIntoGlobalHook(window);
window.$RefreshReg$ ??= () => {};
window.$RefreshSig$ ??= () => (type) => type;
