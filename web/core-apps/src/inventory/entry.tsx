import { createFederatedApp } from "../gatedock";
import { InventoryApp } from "./InventoryApp";

const app = createFederatedApp("inventory", () => <InventoryApp />);

export const mount = app.mount;
export const unmount = app.unmount;
