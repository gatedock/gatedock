import { useState } from "react";
import { Button } from "../shared/Button";
import { Field, TextInput } from "../shared/Field";

type TokenCreateFormProps = {
  principalType: "service_account" | "app";
  busy: boolean;
  onCancel: () => void;
  onCreate: (body: { name: string; description: string; expires_in_days: number }) => Promise<void>;
};

export function TokenCreateForm({ principalType, busy, onCancel, onCreate }: TokenCreateFormProps) {
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [expiresIn, setExpiresIn] = useState(90);
  const helper =
    principalType === "app"
      ? "This token always has the same permissions as this app."
      : "This token always has the same permissions as this service account.";

  return (
    <form
      className="gd-stack"
      onSubmit={(e) => {
        e.preventDefault();
        void onCreate({
          name: name.trim(),
          description: description.trim(),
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
      <p className="gd-muted">{helper}</p>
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
