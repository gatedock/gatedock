import { createMountedApp } from "../gatedock";
import { InventoryApp } from "./InventoryApp";
import { WebConsolesApp } from "./WebConsolesApp";

const app = createMountedApp("inventory", (ctx) =>
  ctx.path === "/consoles" || ctx.path.startsWith("/consoles/") ? <WebConsolesApp /> : <InventoryApp />,
);

export const mount = app.mount;
export const unmount = app.unmount;
