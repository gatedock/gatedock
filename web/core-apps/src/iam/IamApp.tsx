import { useState } from "react";
import type { GateDockContext } from "../gatedock";
import { PageHeader } from "../shared/PageHeader";
import { Tabs } from "../shared/Tabs";
import { Panel } from "../shared/Panel";
import { PERMISSIONS_VIEW_LABEL, PRINCIPALS_VIEW_LABEL, SIGNING_KEYS_VIEW_LABEL } from "./principals";
import { PrincipalsTab } from "./PrincipalsTab";
import { ExplorePermissionsTab } from "./ExplorePermissionsTab";
import { PermissionPrincipalsPage, permissionPathFromContext } from "./PermissionPrincipalsPage";
import { TokensTab } from "./TokensTab";
import { SigningKeysTab } from "./SigningKeysTab";

const TABS = [PRINCIPALS_VIEW_LABEL, PERMISSIONS_VIEW_LABEL, "API Tokens", SIGNING_KEYS_VIEW_LABEL];

type IamAppProps = {
  context: GateDockContext;
};

/** IAM Admin: principals, permission explorer, PATs, and assertion signing keys. */
export function IamApp({ context }: IamAppProps) {
  const [tab, setTab] = useState(0);
  const holdersPath = permissionPathFromContext(context.path || "/");
  const onHoldersPage = (context.path || "").split("?")[0] === "/permissions";

  if (onHoldersPage) {
    if (!holdersPath) {
      return (
        <div className="gd-app">
          <PageHeader title="Permission holders" description="Add a path query parameter to inspect one permission." />
        </div>
      );
    }
    return <PermissionPrincipalsPage context={context} permissionPath={holdersPath} />;
  }

  return (
    <div className="gd-app">
      <PageHeader title="Users & Permissions" />
      <Tabs labels={TABS} active={tab} onChange={setTab} />
      <Panel>
        {tab === 0 ? <PrincipalsTab /> : null}
        {tab === 1 ? <ExplorePermissionsTab context={context} /> : null}
        {tab === 2 ? <TokensTab /> : null}
        {tab === 3 ? <SigningKeysTab /> : null}
      </Panel>
    </div>
  );
}
