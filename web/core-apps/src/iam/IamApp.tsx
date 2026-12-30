import { useState } from "react";
import type { GateDockContext } from "../gatedock";
import { PageHeader } from "../shared/PageHeader";
import { Tabs } from "../shared/Tabs";
import { Panel } from "../shared/Panel";
import { UsersTab } from "./UsersTab";
import { GroupsTab } from "./GroupsTab";
import { RolesTab } from "./RolesTab";
import { GrantsTab } from "./GrantsTab";
import { ExplorePermissionsTab } from "./ExplorePermissionsTab";
import { PermissionPrincipalsPage, permissionPathFromContext } from "./PermissionPrincipalsPage";
import { TokensTab } from "./TokensTab";
import { SigningKeysTab } from "./SigningKeysTab";

const TABS = [
  "Users",
  "Groups",
  "Roles",
  "Grants",
  "Explore Permissions",
  "API Tokens",
  "Signing keys",
];

type IamAppProps = {
  context: GateDockContext;
};

/** IAM Admin: users, groups, roles, grants, permission explorer, PATs, and assertion signing keys. */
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
        {tab === 0 ? <UsersTab /> : null}
        {tab === 1 ? <GroupsTab /> : null}
        {tab === 2 ? <RolesTab /> : null}
        {tab === 3 ? <GrantsTab /> : null}
        {tab === 4 ? <ExplorePermissionsTab context={context} /> : null}
        {tab === 5 ? <TokensTab /> : null}
        {tab === 6 ? <SigningKeysTab /> : null}
      </Panel>
    </div>
  );
}
