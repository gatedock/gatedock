import { useLayoutEffect, useRef, type ReactNode } from "react";
import { formatExactTimestamp, formatTokenMetaLine, tokenStatus } from "./formatRelativeTime";
import { ensureGridStyles } from "./styles";

export type TokenListCardProps = {
  name: string;
  description?: string;
  prefix: string;
  createdAt: string;
  expiresAt?: string | null;
  lastUsedAt?: string | null;
  revokedAt?: string | null;
  actions?: ReactNode;
};

/** Compact two-row token card for dialog lists. */
export function TokenListCard({
  name,
  description,
  prefix,
  createdAt,
  expiresAt,
  lastUsedAt,
  revokedAt,
  actions,
}: TokenListCardProps) {
  const ref = useRef<HTMLLIElement>(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  const status = tokenStatus({ revoked_at: revokedAt, expires_at: expiresAt });
  const meta = formatTokenMetaLine({
    created_at: createdAt,
    expires_at: expiresAt,
    last_used_at: lastUsedAt,
  });
  const createdTitle = formatExactTimestamp(createdAt);
  const expiresTitle = expiresAt ? formatExactTimestamp(expiresAt) : undefined;
  const lastUsedTitle = lastUsedAt ? formatExactTimestamp(lastUsedAt) : undefined;
  const metaTitle = [createdTitle, expiresTitle, lastUsedTitle].filter(Boolean).join(" · ");

  return (
    <li ref={ref} className="gd-token-card">
      <div className="gd-token-card-main">
        <span className="gd-token-card-name">{name}</span>
        {description ? (
          <span className="gd-token-card-desc" title={description}>
            {description}
          </span>
        ) : null}
        <code className="gd-token-card-prefix">{prefix}</code>
        <span className={`gd-token-card-status gd-token-card-status-${status.toLowerCase()}`}>{status}</span>
        {actions ? <div className="gd-token-card-actions">{actions}</div> : null}
      </div>
      <p className="gd-token-card-meta" title={metaTitle}>
        {meta}
      </p>
    </li>
  );
}
