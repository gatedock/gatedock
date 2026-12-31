import { useEffect, useState } from "react";
import { api } from "../api";
import { Button } from "../shared/Button";
import { ErrorState } from "../shared/ErrorState";
import { SIGNING_KEYS_VIEW_LABEL } from "./principals";

type KeyStatus = {
  pinned: boolean;
  rotation_enabled: boolean;
  current_kid: string;
  next_kid?: string;
  previous_kid?: string;
  rotated_at?: string;
  next_rotation_at?: string;
  rotate_every?: string;
  prepublish?: string;
  grace?: string;
};

/** Gateway assertion signing keys and emergency rotation. */
export function SigningKeysTab() {
  const [status, setStatus] = useState<KeyStatus | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function load() {
    const next = await api<KeyStatus>("/apps/iam/api/assertion-keys");
    setStatus(next);
  }

  useEffect(() => {
    load().catch((e: unknown) => {
      setError(e instanceof Error ? e.message : "Failed to load signing keys");
    });
  }, []);

  async function rotateNow() {
    const ok = window.confirm(
      "Rotate the Gateway assertion signing key now? The current key is dropped immediately. Docked Apps will reject assertions until they refetch the JWKS.",
    );
    if (!ok) return;
    setBusy(true);
    setError(null);
    try {
      const next = await api<KeyStatus>("/apps/iam/api/assertion-keys/rotate", { method: "POST" });
      setStatus(next);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : "Failed to rotate signing key");
    } finally {
      setBusy(false);
    }
  }

  if (error && !status) return <ErrorState message={error} />;
  if (!status) return <p>Loading signing keys…</p>;

  return (
    <div className="gd-stack">
      <h3>{SIGNING_KEYS_VIEW_LABEL}</h3>
      {error ? <ErrorState message={error} /> : null}
      <p>
        The Gateway signs every Docked App assertion with the current Ed25519 key. The JWKS publishes
        the current key and, during rotation, the next and previous keys.
      </p>
      <dl>
        <dt>Current kid</dt>
        <dd>
          <code>{status.current_kid}</code>
        </dd>
        {status.next_kid ? (
          <>
            <dt>Next kid</dt>
            <dd>
              <code>{status.next_kid}</code>
            </dd>
          </>
        ) : null}
        {status.previous_kid ? (
          <>
            <dt>Previous kid</dt>
            <dd>
              <code>{status.previous_kid}</code>
            </dd>
          </>
        ) : null}
        <dt>Automatic rotation</dt>
        <dd>{status.pinned ? "Disabled (operator-managed key)" : status.rotation_enabled ? "Enabled" : "Disabled"}</dd>
        {status.rotate_every ? (
          <>
            <dt>Rotate every</dt>
            <dd>{status.rotate_every}</dd>
          </>
        ) : null}
        {status.next_rotation_at ? (
          <>
            <dt>Next rotation</dt>
            <dd>{status.next_rotation_at}</dd>
          </>
        ) : null}
      </dl>
      <div>
        <Button variant="primary" disabled={busy || status.pinned} onClick={() => void rotateNow()}>
          Rotate signing key now
        </Button>
      </div>
      {status.pinned ? (
        <p>This Gateway uses a pinned assertion key from configuration. Remove that key to enable rotation.</p>
      ) : (
        <p>Emergency rotation drops the old key immediately. Apps fail closed until they refetch JWKS on an unknown kid.</p>
      )}
    </div>
  );
}
