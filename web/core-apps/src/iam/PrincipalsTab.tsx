import { useEffect, useMemo, useRef, useState } from "react";
import { Badge, DataGrid } from "@gatedock/ui";
import { api } from "../api";
import type { Principal } from "../types";
import { Button } from "../shared/Button";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Select } from "../shared/Field";
import { AddPrincipalDialog } from "./AddPrincipalDialog";
import { PrincipalDialog } from "./PrincipalDialog";
import { TYPE_FILTERS, filterPrincipals, typeLabel } from "./principals";

export function PrincipalsTab() {
  const rootRef = useRef<HTMLDivElement>(null);
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const [rows, setRows] = useState<Principal[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [type, setType] = useState("all");
  const [query, setQuery] = useState("");
  const [adding, setAdding] = useState(false);
  const [selected, setSelected] = useState<Principal | null>(null);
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
      })
      .catch((e: unknown) => {
        if (!cancelled) setError(e instanceof Error ? e.message : "Failed to load Directory");
      });
    return () => {
      cancelled = true;
    };
  }, [reload]);

  const filtered = useMemo(() => filterPrincipals(rows, type, query), [rows, type, query]);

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
        <Button className="gd-toolbar-end" variant="primary" onClick={() => setAdding(true)}>
          Add
        </Button>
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
            { id: "id", header: "ID", value: "name" },
            {
              id: "status",
              header: "Status",
              value: "status",
              filter: { type: "select", options: ["active", "disabled", "inactive"] },
              cell: (r) => (
                <Badge tone={r.status === "disabled" ? "danger" : r.status === "inactive" ? "warning" : "success"}>
                  {r.status_note ? `${r.status} (${r.status_note})` : r.status}
                </Badge>
              ),
            },
          ]}
          rows={filtered}
          rowKey={(r) => `${r.type}:${r.id}`}
          onRowClick={(r) => setSelected(r)}
        />
      )}
      <AddPrincipalDialog
        open={adding}
        initialFilter={type}
        anchor={anchor}
        onClose={() => setAdding(false)}
        onCreated={(created) => {
          setAdding(false);
          setReload((n) => n + 1);
          setSelected(created);
        }}
      />
      <PrincipalDialog
        principal={selected}
        principals={rows}
        anchor={anchor}
        onClose={() => setSelected(null)}
        onChanged={() => setReload((n) => n + 1)}
      />
    </div>
  );
}
