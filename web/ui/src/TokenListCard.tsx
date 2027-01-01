import { useLayoutEffect, useRef, type ReactNode } from "react";
import {
  formatCreatedPhrase,
  formatExactTimestamp,
  formatExpiryPhrase,
  formatLastUsedPhrase,
  formatScopesChangedPhrase,
  tokenStatus,
} from "./formatRelativeTime";
import { ensureGridStyles } from "./styles";
import {
  UNCOVERED_SCOPE_NOTE,
  tokenScopeCovered,
  tokenScopePath,
  type TokenScopeInput,
} from "./tokenScopes";

export type TokenListCardProps = {
  name: string;
  description?: string;
  prefix: string;
  createdAt: string;
  expiresAt?: string | null;
  lastUsedAt?: string | null;
  revokedAt?: string | null;
  showPrincipal?: boolean;
  principalType?: string;
  principalName?: string;
  scopes?: readonly TokenScopeInput[];
  scopesUpdatedAt?: string | null;
  actions?: ReactNode;
};

/** Compact two-row token card for dialog lists and the All tokens page. */
export function TokenListCard({
  name,
  description,
  prefix,
  createdAt,
  expiresAt,
  lastUsedAt,
  revokedAt,
  showPrincipal = false,
  principalType,
  principalName,
  scopes,
  scopesUpdatedAt,
  actions,
}: TokenListCardProps) {
  const ref = useRef<HTMLLIElement>(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);
  const status = tokenStatus({ revoked_at: revokedAt, expires_at: expiresAt });
  const createdTitle = formatExactTimestamp(createdAt);
  const expiresTitle = expiresAt ? formatExactTimestamp(expiresAt) : undefined;
  const lastUsedTitle = lastUsedAt ? formatExactTimestamp(lastUsedAt) : undefined;
  const scopesChangedTitle = scopesUpdatedAt ? formatExactTimestamp(scopesUpdatedAt) : undefined;

  return (
    <li ref={ref} className="gd-token-card">
      <div className="gd-token-card-main">
        {showPrincipal && (principalType || principalName) ? (
          <span className="gd-token-card-principal">
            {principalType ? <span className="gd-token-card-principal-type">{principalType}</span> : null}
            {principalName ? <span className="gd-token-card-principal-name">{principalName}</span> : null}
          </span>
        ) : null}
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
      <p className="gd-token-card-meta">
        <time dateTime={createdAt} title={createdTitle}>
          {formatCreatedPhrase(createdAt)}
        </time>
        {" · "}
        {expiresAt ? (
          <time dateTime={expiresAt} title={expiresTitle}>
            {formatExpiryPhrase(expiresAt)}
          </time>
        ) : (
          <span>Never expires</span>
        )}
        {" · "}
        {lastUsedAt ? (
          <time dateTime={lastUsedAt} title={lastUsedTitle}>
            {formatLastUsedPhrase(lastUsedAt)}
          </time>
        ) : (
          <span>Never used</span>
        )}
      </p>
      {scopes && scopes.length > 0 ? (
        <ul className="gd-token-card-scopes">
          {scopes.map((scope) => {
            const path = tokenScopePath(scope);
            const covered = tokenScopeCovered(scope);
            return (
              <li key={path}>
                <code
                  className={covered ? "gd-token-card-scope" : "gd-token-card-scope gd-token-card-scope-uncovered"}
                  title={covered ? undefined : UNCOVERED_SCOPE_NOTE}
                >
                  {path}
                </code>
              </li>
            );
          })}
        </ul>
      ) : null}
      {scopesUpdatedAt ? (
        <p className="gd-token-card-scopes-changed">
          <time dateTime={scopesUpdatedAt} title={scopesChangedTitle}>
            {formatScopesChangedPhrase(scopesUpdatedAt)}
          </time>
        </p>
      ) : null}
    </li>
  );
}
