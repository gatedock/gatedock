import { createFederatedApp } from "../gatedock";
import { IamApp } from "./IamApp";

// FederatedMount loads this module and calls mount() / unmount().
const app = createFederatedApp("iam", () => <IamApp />);

export const mount = app.mount;
export const unmount = app.unmount;
