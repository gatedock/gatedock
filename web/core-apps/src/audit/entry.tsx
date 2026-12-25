import { createFederatedApp } from "../gatedock";
import { AuditApp } from "./AuditApp";

const app = createFederatedApp("audit", () => <AuditApp />);

export const mount = app.mount;
export const unmount = app.unmount;
