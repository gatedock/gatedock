import { useState } from "react";
import { PageHeader } from "../shared/PageHeader";
import { Tabs } from "../shared/Tabs";
import { Panel } from "../shared/Panel";
import { UsersTab } from "./UsersTab";
import { GroupsTab } from "./GroupsTab";
import { RolesTab } from "./RolesTab";
import { GrantsTab } from "./GrantsTab";
import { WhoHasTab } from "./WhoHasTab";
import { TokensTab } from "./TokensTab";

const TABS = [
  "Users",
  "Groups",
  "Roles",
  "Grants",
  "Who Has Permission",
  "API Tokens",
];

/** IAM Admin: users, groups, roles, grants, reverse lookup, and PATs. */
export function IamApp() {
  const [tab, setTab] = useState(0);

  return (
    <div className="gd-app">
      <PageHeader title="Users & Permissions" />
      <Tabs labels={TABS} active={tab} onChange={setTab} />
      <Panel>
        {tab === 0 ? <UsersTab /> : null}
        {tab === 1 ? <GroupsTab /> : null}
        {tab === 2 ? <RolesTab /> : null}
        {tab === 3 ? <GrantsTab /> : null}
        {tab === 4 ? <WhoHasTab /> : null}
        {tab === 5 ? <TokensTab /> : null}
      </Panel>
    </div>
  );
}
