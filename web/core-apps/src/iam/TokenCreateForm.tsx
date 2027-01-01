import { useMemo, useState } from "react";
import type { EffectiveGrant } from "../types";
import { Button } from "../shared/Button";
import { Field, TextInput } from "../shared/Field";

type TokenCreateFormProps = {
  grants: EffectiveGrant[];
  busy: boolean;
  onCancel: () => void;
  onCreate: (body: { name: string; description: string; scopes: { path: string }[]; expires_in_days: number }) => Promise<void>;
};

export function TokenCreateForm({ grants, busy, onCancel, onCreate }: TokenCreateFormProps) {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [expiresIn, setExpiresIn] = useState(90);
  const [selected, setSelected] = useState<string[]>([]);

  const paths = useMemo(() => {
    const seen = new Set<string>();
    const out: string[] = [];
    for (const grant of grants) {
      if (!grant.path || seen.has(grant.path)) continue;
      seen.add(grant.path);
      out.push(grant.path);
    }
    return out.sort((a, b) => a.localeCompare(b));
  }, [grants]);

  return (
    <form
      className="gd-stack"
      onSubmit={(e) => {
        e.preventDefault();
        void onCreate({
          name: name.trim(),
          description: description.trim(),
          scopes: selected.map((path) => ({ path })),
          expires_in_days: expiresIn,
        });
      }}
    >
      <Field label="Name" hint="The name is set at creation and cannot be changed later.">
        <TextInput value={name} onChange={(e) => setName(e.target.value)} required maxLength={128} />
      </Field>
      <Field label="Description">
        <TextInput value={description} onChange={(e) => setDescription(e.target.value)} maxLength={512} />
      </Field>
      <Field label="Expires in days">
        <TextInput
          type="number"
          min={1}
          max={365}
          value={expiresIn}
          onChange={(e) => setExpiresIn(Number(e.target.value) || 90)}
        />
      </Field>
      <fieldset>
        <legend>Scopes</legend>
        <p className="gd-muted">Scopes cannot exceed this principal&apos;s effective permissions.</p>
        {paths.length === 0 ? (
          <p className="gd-muted">This principal has no effective permissions to scope.</p>
        ) : (
          paths.map((path) => (
            <label key={path} className="gd-scope-item">
              <input
                type="checkbox"
                checked={selected.includes(path)}
                onChange={(e) => {
                  setSelected((prev) => (e.target.checked ? [...prev, path] : prev.filter((item) => item !== path)));
                }}
              />
              <code>{path}</code>
            </label>
          ))
        )}
      </fieldset>
      <div className="gd-add-row">
        <Button disabled={busy} onClick={onCancel}>
          Cancel
        </Button>
        <Button variant="primary" disabled={busy || !name.trim()} type="submit">
          Create token
        </Button>
      </div>
    </form>
  );
}
