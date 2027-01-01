import { useId, useLayoutEffect, useRef, useState, type FormEvent, type ReactNode } from "react";
import { TokenButton } from "./TokenButton";
import { ensureGridStyles } from "./styles";

export type TokenExpiryChoice = "1" | "7" | "30" | "365" | "never" | "custom";

export type TokenCreateFormProps = {
  busy: boolean;
  helper?: ReactNode;
  submitLabel?: string;
  children?: ReactNode;
  onCancel: () => void;
  onCreate: (body: { name: string; description: string; expires_in_days: number | null }) => void | Promise<void>;
};

export function expiresInDays(choice: TokenExpiryChoice, customDays: number): number | null {
  if (choice === "never") return null;
  if (choice === "custom") return customDays;
  return Number(choice);
}

/** Shared token create form: name, description, and the Expires in select. */
export function TokenCreateForm({
  busy,
  helper,
  submitLabel = "Create token",
  children,
  onCancel,
  onCreate,
}: TokenCreateFormProps) {
  const ref = useRef<HTMLFormElement>(null);
  const nameId = useId();
  const descriptionId = useId();
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [expiryChoice, setExpiryChoice] = useState<TokenExpiryChoice>("30");
  const [customDays, setCustomDays] = useState(30);
  const customInvalid = expiryChoice === "custom" && customDays < 1;

  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);

  function submit(event: FormEvent) {
    event.preventDefault();
    void onCreate({
      name: name.trim(),
      description: description.trim(),
      expires_in_days: expiresInDays(expiryChoice, customDays),
    });
  }

  return (
    <form ref={ref} className="gd-token-form" onSubmit={submit}>
      <div className="gd-token-form-identity">
        <div className="gd-token-field">
          <label className="gd-token-field-label" htmlFor={nameId}>
            Name
          </label>
          <input id={nameId} value={name} onChange={(e) => setName(e.target.value)} required maxLength={128} />
          <span className="gd-token-field-hint">The name is set at creation and cannot be changed later.</span>
        </div>
        <div className="gd-token-field">
          <label className="gd-token-field-label" htmlFor={descriptionId}>
            Description
          </label>
          <input
            id={descriptionId}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            maxLength={512}
          />
        </div>
      </div>
      <label className="gd-token-field">
        <span className="gd-token-field-label">Expires in</span>
        <select value={expiryChoice} onChange={(e) => setExpiryChoice(e.target.value as TokenExpiryChoice)}>
          <option value="1">1 day</option>
          <option value="7">7 days</option>
          <option value="30">30 days</option>
          <option value="365">365 days</option>
          <option value="never">Never</option>
          <option value="custom">Custom…</option>
        </select>
      </label>
      {expiryChoice === "custom" ? (
        <label className="gd-token-field">
          <span className="gd-token-field-label">Custom expiry days</span>
          <input
            type="number"
            min={1}
            value={customDays}
            onChange={(e) => setCustomDays(Number(e.target.value) || 1)}
          />
        </label>
      ) : null}
      {expiryChoice === "never" ? (
        <p className="gd-token-form-note">This token never expires. Revoke it when it's no longer needed.</p>
      ) : null}
      {children}
      {helper ? <div className="gd-token-form-note">{helper}</div> : null}
      <div className="gd-token-form-actions">
        <TokenButton disabled={busy} onClick={onCancel}>
          Cancel
        </TokenButton>
        <TokenButton variant="primary" disabled={busy || !name.trim() || customInvalid} type="submit">
          {submitLabel}
        </TokenButton>
      </div>
    </form>
  );
}
