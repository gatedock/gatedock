import { useCallback, useEffect, useRef, useState } from "react";
import { DataGrid, type DataGridSort } from "@gatedock/ui";
import type { AuditEvent } from "../types";
import { PageHeader } from "../shared/PageHeader";
import { Button } from "../shared/Button";
import { ErrorState } from "../shared/ErrorState";
import { Field } from "../shared/Field";
import { Panel } from "../shared/Panel";

type TimePreset = "5m" | "15m" | "1h" | "24h" | "7d" | "all" | "custom";

type TimeQuery = {
  preset: TimePreset;
  customStart: string;
  customEnd: string;
};

const PRESETS: { id: TimePreset; label: string }[] = [
  { id: "5m", label: "Last 5m" },
  { id: "15m", label: "Last 15m" },
  { id: "1h", label: "Last 1h" },
  { id: "24h", label: "Last 24h" },
  { id: "7d", label: "Last 7d" },
  { id: "all", label: "All" },
  { id: "custom", label: "Custom" },
];

const RELATIVE_MS: Record<Exclude<TimePreset, "all" | "custom">, number> = {
  "5m": 5 * 60 * 1000,
  "15m": 15 * 60 * 1000,
  "1h": 60 * 60 * 1000,
  "24h": 24 * 60 * 60 * 1000,
  "7d": 7 * 24 * 60 * 60 * 1000,
};

const REFRESH_MS = 5000;

/** Default to Last 15m so the first load shows recent activity. */
const DEFAULT_QUERY: TimeQuery = {
  preset: "15m",
  customStart: "",
  customEnd: "",
};

function isAbortError(err: unknown): boolean {
  return err instanceof Error && err.name === "AbortError";
}

/** Convert a datetime-local value (browser local time) to UTC RFC 3339. */
function localDatetimeToRFC3339(value: string): string | null {
  if (!value) return null;
  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) return null;
  return parsed.toISOString();
}

function timeBounds(
  query: TimeQuery,
  now: Date,
): { since?: string; until?: string; error?: string } {
  if (query.preset === "all") return {};
  if (query.preset === "custom") {
    const since = localDatetimeToRFC3339(query.customStart) ?? undefined;
    const until = localDatetimeToRFC3339(query.customEnd) ?? undefined;
    if (query.customStart && !since) return { error: "Invalid start time" };
    if (query.customEnd && !until) return { error: "Invalid end time" };
    if (since && until && since > until) {
      return { error: "Start time must be before or equal to end time" };
    }
    return { since, until };
  }
  // Relative windows slide forward: since = now - duration, until stays open.
  return { since: new Date(now.getTime() - RELATIVE_MS[query.preset]).toISOString() };
}

type GridQuery = {
  pageIndex: number;
  pageSize: number;
  sorting: DataGridSort | null;
  filters: Record<string, string>;
};

const DEFAULT_GRID: GridQuery = {
  pageIndex: 0,
  pageSize: 50,
  sorting: { id: "timestamp", desc: true },
  filters: {},
};

function timeQueryParams(query: TimeQuery, now: Date): { params?: URLSearchParams; error?: string } {
  const bounds = timeBounds(query, now);
  if (bounds.error) return { error: bounds.error };
  const q = new URLSearchParams();
  if (bounds.since) q.set("since", bounds.since);
  if (bounds.until) q.set("until", bounds.until);
  return { params: q };
}

function buildEventsPath(
  query: TimeQuery,
  grid: GridQuery,
  now: Date,
): { path?: string; error?: string } {
  const timed = timeQueryParams(query, now);
  if (timed.error || !timed.params) return { error: timed.error ?? "Invalid time range" };
  const q = timed.params;
  q.set("limit", String(grid.pageSize));
  q.set("offset", String(grid.pageIndex * grid.pageSize));
  if (grid.sorting) {
    q.set("sort", grid.sorting.id);
    q.set("order", grid.sorting.desc ? "desc" : "asc");
  }
  for (const [key, value] of Object.entries(grid.filters)) {
    if (value) q.set(key, value);
  }
  return { path: `/apps/audit/api/events?${q.toString()}` };
}

function csvExportUrl(query: TimeQuery, now: Date): string {
  const timed = timeQueryParams(query, now);
  const encoded = timed.params?.toString() ?? "";
  return encoded ? `/apps/audit/api/events.csv?${encoded}` : "/apps/audit/api/events.csv";
}

/** Audit Log Viewer. Column filters run on the server; time range stays in the grid toolbar. */
export function AuditApp() {
  const [preset, setPreset] = useState<TimePreset>("15m");
  const [customStart, setCustomStart] = useState("");
  const [customEnd, setCustomEnd] = useState("");
  const [autoRefresh, setAutoRefresh] = useState(false);
  const [events, setEvents] = useState<AuditEvent[]>([]);
  const [total, setTotal] = useState(0);
  const [grid, setGrid] = useState<GridQuery>(DEFAULT_GRID);
  const [error, setError] = useState<string | null>(null);

  const appliedRef = useRef<TimeQuery>(DEFAULT_QUERY);
  const gridRef = useRef<GridQuery>(DEFAULT_GRID);
  const abortRef = useRef<AbortController | null>(null);
  const inFlightRef = useRef(false);

  const draftQuery = useCallback(
    (next: Partial<TimeQuery> = {}): TimeQuery => ({
      preset: next.preset ?? preset,
      customStart: next.customStart ?? customStart,
      customEnd: next.customEnd ?? customEnd,
    }),
    [preset, customStart, customEnd],
  );

  const fetchEvents = useCallback(async (query: TimeQuery, nextGrid: GridQuery, replaceInFlight: boolean) => {
    if (inFlightRef.current && !replaceInFlight) {
      return;
    }
    const built = buildEventsPath(query, nextGrid, new Date());
    if (built.error || !built.path) {
      setError(built.error ?? "Invalid time range");
      return;
    }
    if (replaceInFlight) {
      abortRef.current?.abort();
    }
    const ac = new AbortController();
    abortRef.current = ac;
    inFlightRef.current = true;
    try {
      const res = await fetch(built.path, {
        credentials: "same-origin",
        headers: { Accept: "application/json" },
        signal: ac.signal,
      });
      if (!res.ok) {
        throw new Error((await res.text()) || res.statusText);
      }
      const list = (await res.json()) as AuditEvent[] | null;
      if (ac.signal.aborted) return;
      setEvents(list ?? []);
      setTotal(Number(res.headers.get("X-Total-Count") || list?.length || 0));
      setError(null);
    } catch (e: unknown) {
      if (isAbortError(e) || ac.signal.aborted) return;
      setError(e instanceof Error ? e.message : "Failed to load audit log");
    } finally {
      if (abortRef.current === ac) {
        inFlightRef.current = false;
      }
    }
  }, []);

  const applyQuery = useCallback(
    (query: TimeQuery) => {
      appliedRef.current = query;
      const nextGrid = { ...gridRef.current, pageIndex: 0 };
      gridRef.current = nextGrid;
      setGrid(nextGrid);
      void fetchEvents(query, nextGrid, true);
    },
    [fetchEvents],
  );

  useEffect(() => {
    applyQuery(DEFAULT_QUERY);
    return () => {
      abortRef.current?.abort();
    };
  }, [applyQuery]);

  useEffect(() => {
    if (!autoRefresh) return;
    const id = window.setInterval(() => {
      void fetchEvents(appliedRef.current, gridRef.current, false);
    }, REFRESH_MS);
    return () => {
      window.clearInterval(id);
    };
  }, [autoRefresh, fetchEvents]);

  const timeToolbar = (
    <>
      <div className="gd-time-range gd-time-range-compact" role="group" aria-label="Time range">
        {PRESETS.map((p) => (
          <Button
            key={p.id}
            className={preset === p.id ? "active" : undefined}
            aria-pressed={preset === p.id}
            onClick={() => {
              setPreset(p.id);
              applyQuery(draftQuery({ preset: p.id }));
            }}
          >
            {p.label}
          </Button>
        ))}
        <Button
          className={autoRefresh ? "active" : undefined}
          aria-pressed={autoRefresh}
          onClick={() => setAutoRefresh((on) => !on)}
        >
          {autoRefresh ? "Auto-refresh on" : "Auto-refresh"}
        </Button>
      </div>
      {preset === "custom" ? (
        <div className="gd-inline-form">
          <Field label="Start">
            <input
              type="datetime-local"
              step={1}
              value={customStart}
              onChange={(e) => {
                const next = e.target.value;
                setCustomStart(next);
                applyQuery(draftQuery({ preset: "custom", customStart: next }));
              }}
            />
          </Field>
          <Field label="End">
            <input
              type="datetime-local"
              step={1}
              value={customEnd}
              onChange={(e) => {
                const next = e.target.value;
                setCustomEnd(next);
                applyQuery(draftQuery({ preset: "custom", customEnd: next }));
              }}
            />
          </Field>
        </div>
      ) : null}
    </>
  );

  return (
    <div className="gd-app">
      <PageHeader title="Audit Log" />
      <Panel>
        {error ? <ErrorState message={error} /> : null}
        <DataGrid
          gridId="audit.events"
          density="compact"
          mode="server"
          toolbar={timeToolbar}
          exportCsv={{
            filename: "audit-events.csv",
            url: csvExportUrl(appliedRef.current, new Date()),
          }}
          columns={[
            {
              id: "timestamp",
              header: "Time",
              size: 260,
              enableFilter: false,
              cell: (e) => String(e.timestamp ?? ""),
              accessor: (e) => String(e.timestamp ?? ""),
            },
            { id: "event_type", header: "Type", cell: (e) => e.event_type || "", accessor: (e) => e.event_type || "" },
            { id: "actor_username", header: "User", cell: (e) => e.actor_username || "", accessor: (e) => e.actor_username || "" },
            { id: "app_id", header: "App", cell: (e) => e.app_id || "", accessor: (e) => e.app_id || "" },
            { id: "method", header: "Method", cell: (e) => e.method || "", accessor: (e) => e.method || "" },
            { id: "path", header: "Path", cell: (e) => e.path || "", accessor: (e) => e.path || "" },
            { id: "status", header: "Status", cell: (e) => String(e.status ?? ""), accessor: (e) => String(e.status ?? "") },
            { id: "decision", header: "Decision", cell: (e) => e.decision || "", accessor: (e) => e.decision || "" },
            { id: "deny_reason", header: "Deny", cell: (e) => e.deny_reason || "", accessor: (e) => e.deny_reason || "" },
            { id: "audit_note", header: "Note", cell: (e) => e.audit_note || "", accessor: (e) => e.audit_note || "" },
          ]}
          rows={events}
          rowKey={(e, i) => `${e.timestamp}:${e.path}:${i}`}
          server={{
            total,
            pageIndex: grid.pageIndex,
            pageSize: grid.pageSize,
            sorting: grid.sorting,
            filters: grid.filters,
            onChange: (next) => {
              const nextGrid = {
                pageIndex: next.pageIndex,
                pageSize: next.pageSize,
                sorting: next.sorting,
                filters: next.filters,
              };
              gridRef.current = nextGrid;
              setGrid(nextGrid);
              void fetchEvents(appliedRef.current, nextGrid, true);
            },
          }}
        />
      </Panel>
    </div>
  );
}
