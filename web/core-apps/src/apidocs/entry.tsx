import { createMountedApp } from "../gatedock";
import { ApiDocsApp } from "./ApiDocsApp";

const app = createMountedApp("apidocs", () => <ApiDocsApp />);

export const mount = app.mount;
export const unmount = app.unmount;
