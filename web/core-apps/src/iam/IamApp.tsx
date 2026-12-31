import { useEffect, useMemo, useState } from "react";
import type { GateDockContext } from "../gatedock";
import { PageHeader } from "../shared/PageHeader";
import { Tabs } from "../shared/Tabs";
import { Panel } from "../shared/Panel";
import { ErrorState } from "../shared/ErrorState";
import { PERMISSIONS_VIEW_LABEL, PRINCIPALS_VIEW_LABEL, SIGNING_KEYS_VIEW_LABEL } from "./principals";
import { PrincipalsTab } from "./PrincipalsTab";
import { ExplorePermissionsTab } from "./ExplorePermissionsTab";
import { PermissionPrincipalsPage, permissionPathFromContext } from "./PermissionPrincipalsPage";
import { TokensTab } from "./TokensTab";
import { SigningKeysTab } from "./SigningKeysTab";
import { EMPTY_ACCESS, loadIAMAccess, type IAMAccess } from "./access";

type IamAppProps = {
  context: GateDockContext;
};

type TabId = "directory" | "permissions" | "tokens" | "signing";

/** IAM Admin: principals, permission explorer, all tokens, and assertion signing keys. */
export function IamApp({ context }: IamAppProps) {
  const [tab, setTab] = useState(0);
  const [access, setAccess] = useState<IAMAccess>(EMPTY_ACCESS);
  const [accessError, setAccessError] = useState<string | null>(null);
  const holdersPath = permissionPathFromContext(context.path || "/");
  const onHoldersPage = (context.path || "").split("?")[0] === "/permissions";

  useEffect(() => {
    let cancelled = false;
    loadIAMAccess()
      .then((next) => {
        if (!cancelled) {
          setAccess(next);
          setAccessError(null);
        }
      })
      .catch((e: unknown) => {
        if (!cancelled) setAccessError(e instanceof Error ? e.message : "Failed to load IAM access");
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const tabs = useMemo(() => {
    const next: { id: TabId; label: string }[] = [];
    if (access.permissions.directory_read) {
      next.push({ id: "directory", label: PRINCIPALS_VIEW_LABEL });
      next.push({ id: "permissions", label: PERMISSIONS_VIEW_LABEL });
    }
    if (access.permissions.tokens_read) {
      next.push({ id: "tokens", label: "All tokens" });
    }
    if (access.permissions.signing_keys_manage) {
      next.push({ id: "signing", label: SIGNING_KEYS_VIEW_LABEL });
    }
    return next;
  }, [access]);

  const active = Math.min(tab, Math.max(tabs.length - 1, 0));
  const activeId = tabs[active]?.id;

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
      {accessError ? <ErrorState message={accessError} /> : null}
      {tabs.length === 0 && !accessError ? (
        <p className="gd-muted">You can open IAM Admin, but you do not have a Directory, token, or signing-key permission.</p>
      ) : null}
      {tabs.length > 0 ? <Tabs labels={tabs.map((item) => item.label)} active={active} onChange={setTab} /> : null}
      <Panel>
        {activeId === "directory" ? <PrincipalsTab access={access} /> : null}
        {activeId === "permissions" ? <ExplorePermissionsTab context={context} /> : null}
        {activeId === "tokens" ? <TokensTab access={access} /> : null}
        {activeId === "signing" ? <SigningKeysTab /> : null}
      </Panel>
    </div>
  );
}
