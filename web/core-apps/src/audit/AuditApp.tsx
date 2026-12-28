import { useCallback, useEffect, useState } from "react";
import { api } from "../api";
import type { AuditEvent } from "../types";
import { PageHeader } from "../shared/PageHeader";
import { Button } from "../shared/Button";
import { Table } from "../shared/Table";
import { EmptyState } from "../shared/EmptyState";
import { ErrorState } from "../shared/ErrorState";
import { Select } from "../shared/Field";
import { Panel } from "../shared/Panel";

/** Audit Log Viewer with the same filters as the previous server-rendered page. */
export function AuditApp() {
  const [userId, setUserId] = useState("");
  const [appId, setAppId] = useState("");
  const [decision, setDecision] = useState("");
  const [path, setPath] = useState("");
  const [note, setNote] = useState("");
  const [events, setEvents] = useState<AuditEvent[]>([]);
  const [error, setError] = useState<string | null>(null);

  const run = useCallback(async () => {
    const q = new URLSearchParams();
    if (userId) q.set("user_id", userId);
    if (appId) q.set("app_id", appId);
    if (decision) q.set("decision", decision);
    if (path) q.set("path", path);
    if (note) q.set("audit_note", note);
    const list = await api<AuditEvent[]>(`/apps/audit/api/events?${q.toString()}`);
    setEvents(list ?? []);
  }, [userId, appId, decision, path, note]);

  // Load the unfiltered log once when the page opens. Later loads use Filter.
  useEffect(() => {
    run().catch((e: unknown) => {
      setError(e instanceof Error ? e.message : "Failed to load audit log");
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps -- initial load only
  }, []);

  return (
    <div className="gd-app">
      <PageHeader title="Audit Log" />
      <Panel>
        <div className="gd-toolbar">
          <input
            placeholder="user id"
            value={userId}
            onChange={(e) => setUserId(e.target.value)}
          />
          <input
            placeholder="app id"
            value={appId}
            onChange={(e) => setAppId(e.target.value)}
          />
          <Select value={decision} onChange={(e) => setDecision(e.target.value)}>
            <option value="">any decision</option>
            <option value="allow">allow</option>
            <option value="deny">deny</option>
          </Select>
          <input
            placeholder="path contains"
            value={path}
            onChange={(e) => setPath(e.target.value)}
          />
          <input
            placeholder="audit note contains"
            value={note}
            onChange={(e) => setNote(e.target.value)}
          />
          <Button
            variant="primary"
            onClick={() => {
              setError(null);
              run().catch((e: unknown) => {
                setError(e instanceof Error ? e.message : "Filter failed");
              });
            }}
          >
            Filter
          </Button>
        </div>
        {error ? <ErrorState message={error} /> : null}
        {events.length === 0 && !error ? (
          <EmptyState>No audit events match these filters.</EmptyState>
        ) : (
          <Table
            columns={[
              { header: "Time", cell: (e) => String(e.timestamp ?? "") },
              { header: "Type", cell: (e) => e.event_type || "" },
              { header: "User", cell: (e) => e.actor_username || "" },
              { header: "App", cell: (e) => e.app_id || "" },
              { header: "Method", cell: (e) => e.method || "" },
              { header: "Path", cell: (e) => e.path || "" },
              { header: "Status", cell: (e) => String(e.status ?? "") },
              { header: "Decision", cell: (e) => e.decision || "" },
              { header: "Deny", cell: (e) => e.deny_reason || "" },
              { header: "Note", cell: (e) => e.audit_note || "" },
            ]}
            rows={events}
            rowKey={(e, i) => `${e.timestamp}:${e.path}:${i}`}
          />
        )}
      </Panel>
    </div>
  );
}
