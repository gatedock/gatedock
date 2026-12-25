import { createMountedApp } from "../gatedock";
import { InventoryApp } from "./InventoryApp";

const app = createMountedApp("inventory", () => <InventoryApp />);

export const mount = app.mount;
export const unmount = app.unmount;
