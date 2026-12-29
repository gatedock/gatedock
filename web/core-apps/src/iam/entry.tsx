import { createMountedApp } from "../gatedock";
import { IamApp } from "./IamApp";

// MountedApp loads this module and calls mount() / unmount().
const app = createMountedApp("iam", (context) => <IamApp context={context} />);

export const mount = app.mount;
export const unmount = app.unmount;
