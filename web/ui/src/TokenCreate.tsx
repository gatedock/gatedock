import { useState } from "react";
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
  canCreate?: boolean;
  scopeChoices?: readonly string[];
  onCreate: (body: TokenCreateBody) => Promise<string>;
};

function permissionNote(kind: TokenCreateKind): string | null {
  if (kind === "service_account") return "This token always has the same permissions as this service account.";
  if (kind === "app") return "This token always has the same permissions as this app.";
  return null;
}

/** Shared create-token flow: button, form, and the shown-once result panel. */
export function TokenCreate({ kind, canCreate = true, scopeChoices = [], onCreate }: TokenCreateProps) {
  const [creating, setCreating] = useState(false);
  const [busy, setBusy] = useState(false);
  const [shownOnce, setShownOnce] = useState<string | null>(null);
  const [selectedScopes, setSelectedScopes] = useState<string[]>([]);
  const note = permissionNote(kind);

  async function create(body: { name: string; description: string; expires_in_days: number | null }) {
    setBusy(true);
    try {
      const token = await onCreate({
        ...body,
        scopes: kind === "user" ? selectedScopes : [],
      });
      setShownOnce(token);
      setCreating(false);
      setSelectedScopes([]);
    } catch {
      // The caller records the error. Leave the form open.
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="gd-token-create">
      {shownOnce ? <TokenShownOnce token={shownOnce} /> : null}
      {canCreate && !creating ? (
        <div>
          <TokenButton variant="primary" disabled={busy} onClick={() => setCreating(true)}>
            Create token
          </TokenButton>
        </div>
      ) : null}
      {creating ? (
        <TokenCreateForm
          busy={busy}
          helper={note}
          onCancel={() => {
            setCreating(false);
            setSelectedScopes([]);
          }}
          onCreate={create}
        >
          {kind === "user" ? (
            <fieldset className="gd-token-scopes">
              <legend>Scopes</legend>
              <p className="gd-token-form-note">
                Scopes cannot exceed your current permissions. Leave all unchecked for an unscoped token that still
                intersects your grants at request time.
              </p>
              {scopeChoices.length === 0 ? (
                <p className="gd-token-form-note">You have no effective permissions to scope.</p>
              ) : (
                <div className="gd-token-scope-list">
                  {scopeChoices.map((path) => (
                    <label key={path} className="gd-token-scope-item">
                      <input
                        type="checkbox"
                        checked={selectedScopes.includes(path)}
                        onChange={(e) => {
                          setSelectedScopes((prev) =>
                            e.target.checked ? [...prev, path] : prev.filter((item) => item !== path),
                          );
                        }}
                      />
                      <code>{path}</code>
                    </label>
                  ))}
                </div>
              )}
            </fieldset>
          ) : null}
        </TokenCreateForm>
      ) : null}
    </div>
  );
}
