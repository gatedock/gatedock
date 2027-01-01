import { useRef, useState } from "react";
import { ManageGrantsDialog } from "./ManageGrantsDialog";
import { TokenButton } from "./TokenButton";
import { TokenCreateForm } from "./TokenCreateForm";
import { TokenShownOnce } from "./TokenShownOnce";

export type TokenCreateKind = "user" | "service_account" | "app";

export type TokenCreateBody = {
  name: string;
  description: string;
  expires_in_days: number | null;
  scopes: string[];
};

export type TokenCreateProps = {
  kind: TokenCreateKind;
  creating: boolean;
  onCreatingChange: (creating: boolean) => void;
  scopeChoices?: readonly string[];
  effectiveGrants?: readonly string[];
  onCreate: (body: TokenCreateBody) => Promise<string>;
};

function permissionNote(kind: TokenCreateKind): string | null {
  if (kind === "service_account") return "This token always has the same permissions as this service account.";
  if (kind === "app") return "This token always has the same permissions as this app.";
  return null;
}

/** Shared create-token form and the shown-once result panel. The list header owns the create button. */
export function TokenCreate({
  kind,
  creating,
  onCreatingChange,
  scopeChoices = [],
  effectiveGrants = [],
  onCreate,
}: TokenCreateProps) {
  const rootRef = useRef<HTMLDivElement>(null);
  const [busy, setBusy] = useState(false);
  const [shownOnce, setShownOnce] = useState<string | null>(null);
  const [selectedScopes, setSelectedScopes] = useState<string[]>([]);
  const [scopesOpen, setScopesOpen] = useState(false);
  const note = permissionNote(kind);
  const grants = effectiveGrants.length > 0 ? effectiveGrants : scopeChoices;

  async function create(body: { name: string; description: string; expires_in_days: number | null }) {
    setBusy(true);
    try {
      const token = await onCreate({
        ...body,
        scopes: kind === "user" ? selectedScopes : [],
      });
      setShownOnce(token);
      onCreatingChange(false);
      setSelectedScopes([]);
      setScopesOpen(false);
    } catch {
      // The caller records the error. Leave the form open.
    } finally {
      setBusy(false);
    }
  }

  return (
    <div ref={rootRef} className="gd-token-create">
      {shownOnce ? <TokenShownOnce token={shownOnce} /> : null}
      {creating ? (
        <TokenCreateForm
          busy={busy}
          helper={note}
          onCancel={() => {
            onCreatingChange(false);
            setSelectedScopes([]);
            setScopesOpen(false);
          }}
          onCreate={create}
        >
          {kind === "user" ? (
            <fieldset className="gd-token-scopes">
              <legend>Scopes</legend>
              <p className="gd-token-form-note">
                Scopes cannot exceed your current permissions. Leave scopes empty for an unscoped token that still
                intersects your grants at request time.
              </p>
              <div className="gd-token-scope-actions">
                <TokenButton disabled={busy} onClick={() => setScopesOpen(true)}>
                  Manage scopes
                </TokenButton>
                {selectedScopes.length === 0 ? (
                  <span className="gd-token-form-note">No scopes selected. The token stays unscoped.</span>
                ) : null}
              </div>
              {selectedScopes.length > 0 ? (
                <ul className="gd-token-card-scopes">
                  {selectedScopes.map((path) => (
                    <li key={path}>
                      <code className="gd-token-card-scope">{path}</code>
                    </li>
                  ))}
                </ul>
              ) : null}
            </fieldset>
          ) : null}
        </TokenCreateForm>
      ) : null}
      {kind === "user" ? (
        <ManageGrantsDialog
          mode="scopes"
          scopesOpen={scopesOpen}
          scopeSubject="New personal access token"
          scopes={selectedScopes}
          scopeOptions={scopeChoices}
          effectiveGrants={grants}
          anchor={rootRef.current}
          onClose={() => setScopesOpen(false)}
          onScopesChange={(next) => setSelectedScopes(next)}
        />
      ) : null}
    </div>
  );
}
