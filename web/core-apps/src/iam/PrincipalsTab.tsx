import { useEffect, useMemo, useRef, useState } from "react";
import { Badge, DataGrid } from "@gatedock/ui";
import { Plus } from "lucide-react";
import { api } from "../api";
import type { Principal } from "../types";
import { Button } from "../shared/Button";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Select } from "../shared/Field";
import { AddPrincipalDialog } from "./AddPrincipalDialog";
import { ManageGrantsDialog } from "./ManageGrantsDialog";
import { principalKey } from "./manageGrants";
import { PrincipalDialog } from "./PrincipalDialog";
import { TYPE_FILTERS, filterPrincipals, principalEnabledLabel, typeLabel } from "./principals";
import { canCreateAnyPrincipal, type IAMAccess } from "./access";

type PrincipalsTabProps = {
  access: IAMAccess;
};

export function PrincipalsTab({ access }: PrincipalsTabProps) {
  const rootRef = useRef<HTMLDivElement>(null);
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const [rows, setRows] = useState<Principal[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [type, setType] = useState("all");
  const [query, setQuery] = useState("");
  const [adding, setAdding] = useState(false);
  const [selected, setSelected] = useState<Principal | null>(null);
  const [selectedIds, setSelectedIds] = useState<string[]>([]);
  const [managing, setManaging] = useState(false);
  const [reload, setReload] = useState(0);

  useEffect(() => {
    setAnchor(rootRef.current);
  }, []);

  useEffect(() => {
    let cancelled = false;
    api<Principal[]>("/apps/iam/api/principals")
      .then((list) => {
        if (cancelled) return;
        const next = list ?? [];
        setRows(next);
        setError(null);
        setSelected((cur) => (cur ? next.find((p) => p.id === cur.id && p.type === cur.type) ?? cur : null));
        const live = new Set(next.map(principalKey));
        setSelectedIds((cur) => cur.filter((id) => live.has(id)));
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load Directory");
      });
    return () => {
      cancelled = true;
    };
  }, [reload]);

  const filtered = useMemo(() => filterPrincipals(rows, type, query), [rows, type, query]);
  const selectedPrincipals = useMemo(
    () => rows.filter((row) => selectedIds.includes(principalKey(row))),
    [rows, selectedIds],
  );

  return (
    <div className="gd-stack" ref={rootRef}>
      <div className="gd-toolbar">
        <label>
          Type{" "}
          <Select aria-label="Filter by type" value={type} onChange={(e) => setType(e.target.value)}>
            {TYPE_FILTERS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </Select>
        </label>
        <input
          aria-label="Filter Directory"
          placeholder="Filter Directory"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        <div className="gd-toolbar-end gd-toolbar-actions">
          {selectedIds.length > 0 ? (
            <span className="gd-selection-count">
              {selectedIds.length} selected
              <button type="button" className="gd-link-btn" onClick={() => setSelectedIds([])}>
                Clear
              </button>
            </span>
          ) : null}
          {access.permissions.directory_read ? (
            <Button disabled={selectedIds.length === 0} onClick={() => setManaging(true)}>
              Manage Grants
            </Button>
          ) : null}
          {canCreateAnyPrincipal(access) ? (
            <Button variant="primary" onClick={() => setAdding(true)}>
              <Plus size={16} aria-hidden="true" />
              Add
            </Button>
          ) : null}
        </div>
      </div>
      {error ? <ErrorState message={error} /> : null}
      {filtered.length === 0 && !error ? (
        <EmptyState>No Directory entries match this filter.</EmptyState>
      ) : (
        <DataGrid
          gridId="iam.principals"
          exportCsv={{ filename: "iam-directory.csv" }}
          columns={[
            {
              id: "type",
              header: "Type",
              value: (r) => typeLabel(r.type),
              filter: { type: "select" },
              cell: (r) => <Badge>{typeLabel(r.type)}</Badge>,
            },
            { id: "name", header: "Name", value: (r) => r.display_name || r.name },
            {
              id: "description",
              header: "Description",
              value: (r) => r.description ?? "",
              width: 220,
              cell: (r) => {
                const text = r.description ?? "";
                return (
                  <span className="gd-cell-clip" title={text || undefined}>
                    {text}
                  </span>
                );
              },
            },
            { id: "id", header: "ID", value: "name" },
            {
              id: "enabled",
              header: "Enabled",
              value: (r) => principalEnabledLabel(r),
              filter: { type: "select", options: ["Enabled", "Disabled"] },
              cell: (r) => {
                const label = principalEnabledLabel(r);
                return (
                  <Badge tone={label === "Disabled" ? "danger" : "success"}>
                    {r.status_note ? `${label} (${r.status_note})` : label}
                  </Badge>
                );
              },
            },
          ]}
          rows={filtered}
          rowKey={principalKey}
          selectable
          selectedIds={selectedIds}
          onSelectedIdsChange={setSelectedIds}
          onRowClick={(r) => setSelected(r)}
        />
      )}
      <AddPrincipalDialog
        open={adding}
        initialFilter={type}
        access={access}
        appIds={rows.filter((row) => row.type === "app").map((row) => row.id)}
        anchor={anchor}
        onClose={() => setAdding(false)}
        onCreated={(created) => {
          setAdding(false);
          setReload((n) => n + 1);
          setSelected(created);
        }}
      />
      <ManageGrantsDialog
        principals={managing ? selectedPrincipals : []}
        access={access}
        anchor={anchor}
        onClose={() => setManaging(false)}
        onChanged={() => setReload((n) => n + 1)}
      />
      <PrincipalDialog
        principal={selected}
        principals={rows}
        access={access}
        anchor={anchor}
        onClose={() => setSelected(null)}
        onChanged={() => setReload((n) => n + 1)}
      />
    </div>
  );
}
