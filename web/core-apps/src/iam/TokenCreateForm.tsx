import { useState } from "react";
import { Button } from "../shared/Button";
import { Field, Select, TextInput } from "../shared/Field";

type ExpiryChoice = "1" | "7" | "30" | "365" | "never" | "custom";

type TokenCreateFormProps = {
  principalType: "service_account" | "app";
  busy: boolean;
  onCancel: () => void;
  onCreate: (body: { name: string; description: string; expires_in_days: number | null }) => Promise<void>;
};

function expiresInDays(choice: ExpiryChoice, customDays: number): number | null {
  if (choice === "never") return null;
  if (choice === "custom") return customDays;
  return Number(choice);
}

export function TokenCreateForm({ principalType, busy, onCancel, onCreate }: TokenCreateFormProps) {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [expiryChoice, setExpiryChoice] = useState<ExpiryChoice>("30");
  const [customDays, setCustomDays] = useState(30);
  const helper =
    principalType === "app"
      ? "This token always has the same permissions as this app."
      : "This token always has the same permissions as this service account.";
  const customInvalid = expiryChoice === "custom" && customDays < 1;

  return (
    <form
      className="gd-stack"
      onSubmit={(e) => {
        e.preventDefault();
        void onCreate({
          name: name.trim(),
          description: description.trim(),
          expires_in_days: expiresInDays(expiryChoice, customDays),
        });
      }}
    >
      <Field label="Name" hint="The name is set at creation and cannot be changed later.">
        <TextInput value={name} onChange={(e) => setName(e.target.value)} required maxLength={128} />
      </Field>
      <Field label="Description">
        <TextInput value={description} onChange={(e) => setDescription(e.target.value)} maxLength={512} />
      </Field>
      <Field label="Expires in">
        <Select value={expiryChoice} onChange={(e) => setExpiryChoice(e.target.value as ExpiryChoice)}>
          <option value="1">1 day</option>
          <option value="7">7 days</option>
          <option value="30">30 days</option>
          <option value="365">365 days</option>
          <option value="never">Never</option>
          <option value="custom">Custom…</option>
        </Select>
      </Field>
      {expiryChoice === "custom" ? (
        <Field label="Custom expiry days">
          <TextInput
            type="number"
            min={1}
            value={customDays}
            onChange={(e) => setCustomDays(Number(e.target.value) || 1)}
          />
        </Field>
      ) : null}
      {expiryChoice === "never" ? (
        <p className="gd-muted">This token never expires. Revoke it when it's no longer needed.</p>
      ) : null}
      <p className="gd-muted">{helper}</p>
      <div className="gd-add-row">
        <Button disabled={busy} onClick={onCancel}>
          Cancel
        </Button>
        <Button variant="primary" disabled={busy || !name.trim() || customInvalid} type="submit">
          Create token
        </Button>
      </div>
    </form>
  );
}
