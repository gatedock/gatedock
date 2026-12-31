import { useEffect, useState } from "react";
import { Dialog } from "@gatedock/ui";
import { api } from "../api";
import type { Principal } from "../types";
import { Button } from "../shared/Button";
import { ErrorState } from "../shared/ErrorState";
import { Field, Select, TextInput } from "../shared/Field";
import { ADDABLE_TYPES, initialAddType } from "./principals";

type AddableType = (typeof ADDABLE_TYPES)[number]["value"];

type AddPrincipalDialogProps = {
  open: boolean;
  initialFilter?: string;
  anchor: HTMLElement | null;
  onClose: () => void;
  onCreated: (created: Principal) => void;
};

function errorText(err: unknown): string {
  const raw = err instanceof Error ? err.message : "Create failed";
  try {
    const parsed = JSON.parse(raw) as { error?: string };
    if (parsed.error) return parsed.error;
  } catch {
    /* plain text */
  }
  return raw;
}

export function AddPrincipalDialog({ open, initialFilter = "all", anchor, onClose, onCreated }: AddPrincipalDialogProps) {
  const [type, setType] = useState<AddableType | "">("");
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [password, setPassword] = useState("");
  const [name, setName] = useState("");
  const [label, setLabel] = useState("");
  const [description, setDescription] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  function reset() {
    setType(initialAddType(initialFilter));
    setUsername("");
    setEmail("");
    setDisplayName("");
    setPassword("");
    setName("");
    setLabel("");
    setDescription("");
    setError(null);
    setBusy(false);
  }

  useEffect(() => {
    if (!open) return;
    setType(initialAddType(initialFilter));
  }, [open, initialFilter]);

  function close() {
    reset();
    onClose();
  }

  const canCreate =
    type === "user"
      ? Boolean(username.trim() && password)
      : type === "role"
        ? Boolean(name.trim())
        : type === "group" || type === "service_account"
          ? Boolean(name.trim())
          : false;

  async function create() {
    if (!type || !canCreate) return;
    setBusy(true);
    setError(null);
    try {
      if (type === "user") {
        const created = await api<{ id: string; username: string; display_name: string; email: string }>(
          "/apps/iam/api/users",
          {
            method: "POST",
            body: JSON.stringify({
              username: username.trim(),
              email: email.trim(),
              display_name: displayName.trim() || username.trim(),
              password,
            }),
          },
        );
        onCreated({
          type: "user",
          id: created.id,
          name: created.username,
          display_name: created.display_name || created.username,
          email: created.email,
          status: "active",
        });
      } else if (type === "group") {
        const created = await api<{ id: string; name: string; description: string }>("/apps/iam/api/groups", {
          method: "POST",
          body: JSON.stringify({ name: name.trim(), description }),
        });
        onCreated({
          type: "group",
          id: created.id,
          name: created.name,
          display_name: created.name,
          description: created.description,
          status: "active",
        });
      } else if (type === "role") {
        const created = await api<{ id: string; name: string; label: string; description?: string }>(
          "/apps/iam/api/roles",
          {
            method: "POST",
            body: JSON.stringify({ name: name.trim(), label: label.trim() || name.trim(), description }),
          },
        );
        onCreated({
          type: "role",
          id: created.id,
          name: created.name,
          display_name: created.label || created.name,
          description: created.description,
          status: "active",
          label: created.label,
        });
      } else {
        const created = await api<{ id: string; name: string; description: string }>(
          "/apps/iam/api/service-accounts",
          {
            method: "POST",
            body: JSON.stringify({ name: name.trim(), description }),
          },
        );
        onCreated({
          type: "service_account",
          id: created.id,
          name: created.name,
          display_name: created.name,
          description: created.description,
          status: "active",
        });
      }
      reset();
    } catch (e: unknown) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Dialog
      open={open}
      title="Add principal"
      anchor={anchor}
      onClose={close}
      footer={
        <>
          <Button disabled={busy} onClick={close}>
            Cancel
          </Button>
          <Button variant="primary" disabled={busy || !canCreate} onClick={() => void create()}>
            Create
          </Button>
        </>
      }
    >
      {error ? <ErrorState message={error} /> : null}
      <Field label="Type">
        <Select
          aria-label="Principal type"
          value={type}
          onChange={(e) => setType(e.target.value as AddableType | "")}
        >
          <option value="">Select a type…</option>
          {ADDABLE_TYPES.map((opt) => (
            <option key={opt.value} value={opt.value}>
              {opt.label}
            </option>
          ))}
        </Select>
      </Field>
      {type === "user" ? (
        <>
          <Field label="Username">
            <TextInput value={username} onChange={(e) => setUsername(e.target.value)} />
          </Field>
          <Field label="Email">
            <TextInput value={email} onChange={(e) => setEmail(e.target.value)} />
          </Field>
          <Field label="Display name">
            <TextInput value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
          </Field>
          <Field label="Password">
            <TextInput type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
          </Field>
        </>
      ) : null}
      {type === "group" || type === "service_account" ? (
        <>
          <Field label="Name">
            <TextInput value={name} onChange={(e) => setName(e.target.value)} />
          </Field>
          <Field label="Description">
            <TextInput value={description} onChange={(e) => setDescription(e.target.value)} />
          </Field>
        </>
      ) : null}
      {type === "role" ? (
        <>
          <Field label="Name">
            <TextInput value={name} onChange={(e) => setName(e.target.value)} placeholder="helpdesk-tier-1" />
          </Field>
          <Field label="Label">
            <TextInput value={label} onChange={(e) => setLabel(e.target.value)} placeholder="Helpdesk Tier 1" />
          </Field>
          <Field label="Description">
            <TextInput value={description} onChange={(e) => setDescription(e.target.value)} />
          </Field>
        </>
      ) : null}
      {!type ? <p className="gd-muted">Apps are created in App Inventory.</p> : null}
    </Dialog>
  );
}
