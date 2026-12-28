/**
 * React Fast Refresh preamble for Core Docked Apps loaded from this Vite origin.
 *
 * The Console page is served by :5173, so this server's index.html preamble never
 * runs. Import this module before react-dom so the :5175 refresh runtime can
 * patch the Core Apps React renderer.
 */
// Vite serves this virtual module in dev. tsc does not resolve the absolute path.
// @ts-ignore -- @vitejs/plugin-react runtime
import * as RefreshRuntime from "/@react-refresh";

RefreshRuntime.injectIntoGlobalHook(window);
window.$RefreshReg$ ??= () => {};
window.$RefreshSig$ ??= () => (type) => type;
