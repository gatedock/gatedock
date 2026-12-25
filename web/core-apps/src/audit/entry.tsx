import { createMountedApp } from "../gatedock";
import { AuditApp } from "./AuditApp";

const app = createMountedApp("audit", () => <AuditApp />);

export const mount = app.mount;
export const unmount = app.unmount;
