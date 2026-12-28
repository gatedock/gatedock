import { useState } from "react";
import { api } from "../api";
import type { WhoHasRow } from "../types";
import { Button } from "../shared/Button";
import { Table } from "../shared/Table";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";

export function WhoHasTab() {
  const [app, setApp] = useState("calc-api");
  const [category, setCategory] = useState("Routes");
  const [path, setPath] = useState("/*");
  const [rows, setRows] = useState<WhoHasRow[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function lookup() {
    setError(null);
    try {
      const q = new URLSearchParams({ app, category, path });
      const res = await api<WhoHasRow[]>(`/apps/iam/api/who?${q.toString()}`);
      setRows(res ?? []);
    } catch (e: unknown) {
      setRows(null);
      setError(e instanceof Error ? e.message : "Lookup failed");
    }
  }

  return (
    <div className="gd-stack">
      <h3>Who Has Permission</h3>
      <div className="gd-toolbar">
        <input
          placeholder="app id"
          value={app}
          onChange={(e) => setApp(e.target.value)}
        />
        <input
          placeholder="category"
          value={category}
          onChange={(e) => setCategory(e.target.value)}
        />
        <input
          placeholder="path"
          value={path}
          onChange={(e) => setPath(e.target.value)}
        />
        <Button variant="primary" onClick={() => void lookup()}>
          Lookup
        </Button>
      </div>
      {error ? <ErrorState message={error} /> : null}
      {rows && rows.length === 0 ? <EmptyState>No users have this permission.</EmptyState> : null}
      {rows && rows.length > 0 ? (
        <Table
          columns={[
            { header: "User", cell: (r) => r.username },
            { header: "Via", cell: (r) => r.via },
            { header: "Grant path", cell: (r) => r.grant_path },
          ]}
          rows={rows}
          rowKey={(r, i) => `${r.username}:${r.grant_path}:${i}`}
        />
      ) : null}
    </div>
  );
}
