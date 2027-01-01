import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Check, Copy } from "lucide-react";
import { IconButton } from "./IconButton";
import { ensureGridStyles } from "./styles";

export type TokenShownOnceProps = {
  token: string;
};

const COPIED_MS = 2000;

/** Highlighted panel that shows a newly minted token once, with a copy button. */
export function TokenShownOnce({ token }: TokenShownOnceProps) {
  const rootRef = useRef<HTMLDivElement>(null);
  const [copied, setCopied] = useState(false);

  useLayoutEffect(() => {
    ensureGridStyles(rootRef.current);
  }, []);

  useEffect(() => {
    if (!copied) return;
    const timer = window.setTimeout(() => setCopied(false), COPIED_MS);
    return () => window.clearTimeout(timer);
  }, [copied]);

  async function copyToken() {
    try {
      await navigator.clipboard.writeText(token);
      setCopied(true);
    } catch {
      setCopied(false);
    }
  }

  return (
    <div ref={rootRef} className="gd-token-once" role="status">
      <p className="gd-token-once-title">Token (shown once)</p>
      <div className="gd-token-once-row">
        <input
          className="gd-token-once-value"
          value={token}
          readOnly
          spellCheck={false}
          aria-label="Token"
          onFocus={(event) => event.currentTarget.select()}
        />
        <IconButton label="Copy token" onClick={() => void copyToken()}>
          {copied ? <Check size={16} aria-hidden="true" /> : <Copy size={16} aria-hidden="true" />}
        </IconButton>
        {copied ? <span className="gd-token-once-copied">Copied</span> : null}
      </div>
      <p className="gd-token-once-note">Copy this token now. You won't be able to see it again.</p>
    </div>
  );
}
