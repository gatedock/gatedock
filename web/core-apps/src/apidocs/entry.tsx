import { createFederatedApp } from "../gatedock";
import { ApiDocsApp } from "./ApiDocsApp";

const app = createFederatedApp("apidocs", () => <ApiDocsApp />);

export const mount = app.mount;
export const unmount = app.unmount;
