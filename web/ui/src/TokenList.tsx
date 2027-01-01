import { useLayoutEffect, useRef, type ReactNode } from "react";
import { Plus } from "lucide-react";
import { tokenStatus } from "./formatRelativeTime";
import { IconButton } from "./IconButton";
import { ensureGridStyles } from "./styles";
import { TokenButton } from "./TokenButton";
import { TokenDeleteButton } from "./TokenDeleteButton";
import { TokenListCard } from "./TokenListCard";
import type { TokenScopeInput } from "./tokenScopes";

export type TokenListItem = {
  id: string;
  name: string;
  description?: string;
  prefix: string;
  created_at: string;
  expires_at?: string | null;
  last_used_at?: string | null;
  revoked_at?: string | null;
  owner_type?: string;
  owner_name?: string;
  owner_id?: string;
  scopes?: TokenScopeInput[];
  scopes_updated_at?: string | null;
};

export type TokenListProps = {
  tokens: readonly TokenListItem[];
  busy?: boolean;
  canAct?: boolean;
  showPrincipal?: boolean;
  showScopes?: boolean;
  principalType?: (token: TokenListItem) => string;
  empty?: ReactNode;
  heading?: ReactNode;
  headerNote?: ReactNode;
  canCreate?: boolean;
  onCreate?: () => void;
  createPanel?: ReactNode;
  onRevoke: (id: string) => void | Promise<void>;
  onDelete: (id: string) => void | Promise<void>;
  onEditScopes?: (token: TokenListItem) => void;
};

function isUserPAT(token: TokenListItem): boolean {
  return !token.owner_type || token.owner_type === "user";
}

/** Shared token card list with Revoke, then Delete. */
export function TokenList({
  tokens,
  busy = false,
  canAct = true,
  showPrincipal = false,
  showScopes = false,
  principalType,
  empty,
  heading,
  headerNote,
  canCreate = false,
  onCreate,
  createPanel,
  onRevoke,
  onDelete,
  onEditScopes,
}: TokenListProps) {
  const ref = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    ensureGridStyles(ref.current);
  }, []);

  const list =
    tokens.length === 0 ? (
      empty ?? null
    ) : (
      <ul className="gd-token-list">
        {tokens.map((token) => {
          const active = tokenStatus(token) === "Active";
          const userPAT = isUserPAT(token);
          return (
            <TokenListCard
              key={token.id}
              name={token.name}
              description={token.description}
              prefix={token.prefix}
              createdAt={token.created_at}
              expiresAt={token.expires_at}
              lastUsedAt={token.last_used_at}
              revokedAt={token.revoked_at}
              showPrincipal={showPrincipal}
              principalType={principalType ? principalType(token) : token.owner_type}
              principalName={token.owner_name || token.owner_id}
              scopes={showScopes && userPAT ? token.scopes : undefined}
              scopesUpdatedAt={showScopes && userPAT ? token.scopes_updated_at : undefined}
              actions={
                canAct ? (
                  active ? (
                    <>
                      {onEditScopes && userPAT ? (
                        <TokenButton
                          disabled={busy}
                          onClick={(e) => {
                            e.stopPropagation();
                            onEditScopes(token);
                          }}
                        >
                          Edit scopes
                        </TokenButton>
                      ) : null}
                      <TokenButton
                        disabled={busy}
                        onClick={(e) => {
                          e.stopPropagation();
                          void onRevoke(token.id);
                        }}
                      >
                        Revoke
                      </TokenButton>
                    </>
                  ) : (
                    <TokenDeleteButton
                      name={token.name}
                      disabled={busy}
                      onClick={() => {
                        if (!window.confirm("Delete this token? It cannot be recovered.")) return;
                        void onDelete(token.id);
                      }}
                    />
                  )
                ) : null
              }
            />
          );
        })}
      </ul>
    );

  if (!heading && !createPanel) return list;

  return (
    <div ref={ref} className="gd-token-section">
      {heading ? (
        <div className="gd-token-list-head">
          <h3 className="gd-token-list-heading">{heading}</h3>
          {canCreate && onCreate ? (
            <IconButton label="Create token" disabled={busy} onClick={onCreate}>
              <Plus size={16} aria-hidden="true" />
            </IconButton>
          ) : null}
        </div>
      ) : null}
      {headerNote}
      {createPanel}
      {list}
    </div>
  );
}
