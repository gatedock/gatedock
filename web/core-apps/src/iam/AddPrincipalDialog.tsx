import { useEffect, useState } from "react";
import { Dialog } from "@gatedock/ui";
import { api } from "../api";
import type { Principal } from "../types";
import { Button } from "../shared/Button";
import { ErrorState } from "../shared/ErrorState";
import { Field, Select, TextInput } from "../shared/Field";
import { ADDABLE_TYPES, APP_PRINCIPAL_ADD_MESSAGE, canCreatePrincipal, initialAddType } from "./principals";
import type { IAMAccess } from "./access";
import {
  isNameServerError,
  nameErrorFromServer,
  serverErrorTargetsLabel,
  validatePrincipalName,
  type PrincipalNameKind,
} from "./nameRules";

type AddableType = (typeof ADDABLE_TYPES)[number]["value"];

type AddPrincipalDialogProps = {
  open: boolean;
  initialFilter?: string;
  access: IAMAccess;
  appIds?: string[];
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

function nameKind(type: string): PrincipalNameKind {
  if (type === "role") return "custom-role";
  return "principal";
}

export function AddPrincipalDialog({
  open,
  initialFilter = "all",
  access,
  appIds = [],
  anchor,
  onClose,
  onCreated,
}: AddPrincipalDialogProps) {
  const addableTypes = ADDABLE_TYPES.filter((opt) => {
    if (opt.value === "user") return access.permissions.users_create;
    if (opt.value === "group") return access.permissions.groups_create;
    if (opt.value === "role") return access.permissions.roles_create;
    if (opt.value === "service_account") return access.permissions.service_accounts_create;
    return false;
  });
  const addingApp = initialFilter === "app";
  const [type, setType] = useState<AddableType | "">("");
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [password, setPassword] = useState("");
  const [name, setName] = useState("");
  const [label, setLabel] = useState("");
  const [description, setDescription] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [nameServerError, setNameServerError] = useState<string | null>(null);
  const [labelServerError, setLabelServerError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  function allowedType(filter: string): AddableType | "" {
    const preferred = initialAddType(filter);
    if (preferred && addableTypes.some((opt) => opt.value === preferred)) return preferred;
    if (!preferred) return "";
    return addableTypes[0]?.value ?? "";
  }

  function reset() {
    setType(allowedType(initialFilter));
    setUsername("");
    setEmail("");
    setDisplayName("");
    setPassword("");
    setName("");
    setLabel("");
    setDescription("");
    setError(null);
    setNameServerError(null);
    setLabelServerError(null);
    setBusy(false);
  }

  useEffect(() => {
    if (!open) return;
    setType(allowedType(initialFilter));
    setNameServerError(null);
    setLabelServerError(null);
    setError(null);
  }, [open, initialFilter]);

  function close() {
    reset();
    onClose();
  }

  const kind = nameKind(type);
  const nameClientError =
    type === "group" || type === "role" || type === "service_account"
      ? validatePrincipalName(name, { kind, appIds })
      : null;
  const labelClientError = type === "role" && label.trim() ? validatePrincipalName(label, { kind: "role-label" }) : null;
  const nameFieldError = nameClientError || nameServerError;
  const labelFieldError = labelClientError || labelServerError;
  const canCreate =
    !addingApp &&
    canCreatePrincipal(type, { username, password, name }) &&
    !nameClientError &&
    !labelClientError;

  async function create() {
    if (!type || !canCreate) return;
    setBusy(true);
    setError(null);
    setNameServerError(null);
    setLabelServerError(null);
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
          enabled: true,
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
          enabled: true,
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
          enabled: true,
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
          enabled: true,
        });
      }
      reset();
    } catch (e: unknown) {
      const message = errorText(e);
      if (type !== "user" && isNameServerError(message)) {
        const mapped = nameErrorFromServer(message, serverErrorTargetsLabel(message) ? "role-label" : kind);
        if (serverErrorTargetsLabel(message)) setLabelServerError(mapped);
        else setNameServerError(mapped);
      } else {
        setError(message);
      }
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
          {addingApp ? null : (
            <Button variant="primary" disabled={busy || !canCreate} onClick={() => void create()}>
              Create
            </Button>
          )}
        </>
      }
    >
      {error ? <ErrorState message={error} /> : null}
      {addingApp ? (
        <p className="gd-muted">{APP_PRINCIPAL_ADD_MESSAGE}</p>
      ) : (
        <>
          <Field label="Type">
            <Select
              aria-label="Principal type"
              value={type}
              onChange={(e) => {
                setType(e.target.value as AddableType | "");
                setName("");
                setLabel("");
                setNameServerError(null);
                setLabelServerError(null);
                setError(null);
              }}
            >
              <option value="">Select a type…</option>
              {addableTypes.map((opt) => (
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
              <Field label="Name" error={nameFieldError ?? undefined}>
                <TextInput
                  value={name}
                  onChange={(e) => {
                    setName(e.target.value);
                    setNameServerError(null);
                  }}
                />
              </Field>
              <Field label="Description">
                <TextInput value={description} onChange={(e) => setDescription(e.target.value)} />
              </Field>
            </>
          ) : null}
          {type === "role" ? (
            <>
              <Field label="Name" error={nameFieldError ?? undefined}>
                <TextInput
                  value={name}
                  onChange={(e) => {
                    setName(e.target.value);
                    setNameServerError(null);
                  }}
                  placeholder="helpdesk-tier-1"
                />
              </Field>
              <Field label="Label" error={labelFieldError ?? undefined}>
                <TextInput
                  value={label}
                  onChange={(e) => {
                    setLabel(e.target.value);
                    setLabelServerError(null);
                  }}
                  placeholder="Helpdesk Tier 1"
                />
              </Field>
              <Field label="Description">
                <TextInput value={description} onChange={(e) => setDescription(e.target.value)} />
              </Field>
            </>
          ) : null}
        </>
      )}
    </Dialog>
  );
}
