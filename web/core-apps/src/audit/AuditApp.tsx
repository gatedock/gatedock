import { useCallback, useEffect, useRef, useState } from "react";
import {
  Badge,
  DataGrid,
  DEFAULT_BATCH_SIZE,
  httpMethodTone,
  httpStatusTone,
  type DataGridSort,
} from "@gatedock/ui";
import type { AuditEvent, DockedApp } from "../types";
import { api } from "../api";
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
const KNOWN_APP_IDS = ["iam", "inventory", "audit", "apidocs", "console", "auth", "mcp"];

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
  sorting: DataGridSort | null;
  filters: Record<string, string>;
};

const DEFAULT_GRID: GridQuery = {
  sorting: { id: "timestamp", desc: true },
  filters: {},
};

type AuditPage = {
  events: AuditEvent[];
  next_cursor: string;
  total?: number;
  total_capped?: boolean;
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
  cursor: string,
  batchSize: number,
): { path?: string; error?: string } {
  const timed = timeQueryParams(query, now);
  if (timed.error || !timed.params) return { error: timed.error ?? "Invalid time range" };
  const q = timed.params;
  q.set("limit", String(batchSize));
  if (cursor) q.set("cursor", cursor);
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

function eventKey(event: AuditEvent): string {
  return String(event.id ?? `${event.timestamp}:${event.path}:${event.audit_note ?? ""}`);
}

function decisionTone(decision: string) {
  if (decision === "allow") return "success" as const;
  if (decision === "deny") return "danger" as const;
  return "neutral" as const;
}

/** Audit Log Viewer. Column filters run on the server; time range stays in the grid toolbar. */
export function AuditApp({ batchSize = DEFAULT_BATCH_SIZE }: { batchSize?: number }) {
  const [preset, setPreset] = useState<TimePreset>("15m");
  const [customStart, setCustomStart] = useState("");
  const [customEnd, setCustomEnd] = useState("");
  const [autoRefresh, setAutoRefresh] = useState(false);
  const [events, setEvents] = useState<AuditEvent[]>([]);
  const [total, setTotal] = useState<number | undefined>(undefined);
  const [totalCapped, setTotalCapped] = useState(false);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(false);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [grid, setGrid] = useState<GridQuery>(DEFAULT_GRID);
  const [error, setError] = useState<string | null>(null);
  const [appOptions, setAppOptions] = useState<string[]>(KNOWN_APP_IDS);

  const appliedRef = useRef<TimeQuery>(DEFAULT_QUERY);
  const gridRef = useRef<GridQuery>(DEFAULT_GRID);
  const eventsRef = useRef<AuditEvent[]>([]);
  const cursorRef = useRef("");
  const abortRef = useRef<AbortController | null>(null);
  const inFlightRef = useRef(false);
  const scrolledPastFirstRef = useRef(false);

  const draftQuery = useCallback(
    (next: Partial<TimeQuery> = {}): TimeQuery => ({
      preset: next.preset ?? preset,
      customStart: next.customStart ?? customStart,
      customEnd: next.customEnd ?? customEnd,
    }),
    [preset, customStart, customEnd],
  );

  const fetchPage = useCallback(
    async (query: TimeQuery, nextGrid: GridQuery, cursor: string, signal: AbortSignal) => {
      const built = buildEventsPath(query, nextGrid, new Date(), cursor, batchSize);
      if (built.error || !built.path) {
        throw new Error(built.error ?? "Invalid time range");
      }
      const res = await fetch(built.path, {
        credentials: "same-origin",
        headers: { Accept: "application/json" },
        signal,
      });
      if (!res.ok) {
        throw new Error((await res.text()) || res.statusText);
      }
      const body = (await res.json()) as AuditPage;
      return {
        events: body.events ?? [],
        nextCursor: body.next_cursor ?? "",
        total: body.total,
        totalCapped: Boolean(body.total_capped),
      };
    },
    [batchSize],
  );

  const loadFirst = useCallback(
    async (query: TimeQuery, nextGrid: GridQuery, replaceInFlight: boolean) => {
      if (inFlightRef.current && !replaceInFlight) return;
      const built = buildEventsPath(query, nextGrid, new Date(), "", batchSize);
      if (built.error || !built.path) {
        setError(built.error ?? "Invalid time range");
        return;
      }
      if (replaceInFlight) abortRef.current?.abort();
      const ac = new AbortController();
      abortRef.current = ac;
      inFlightRef.current = true;
      setLoading(true);
      setLoadError(null);
      try {
        const page = await fetchPage(query, nextGrid, "", ac.signal);
        if (ac.signal.aborted) return;
        eventsRef.current = page.events;
        cursorRef.current = page.nextCursor;
        scrolledPastFirstRef.current = false;
        setEvents(page.events);
        setHasMore(Boolean(page.nextCursor));
        setTotal(page.total);
        setTotalCapped(page.totalCapped);
        setError(null);
      } catch (e: unknown) {
        if (isAbortError(e) || ac.signal.aborted) return;
        const message = e instanceof Error ? e.message : "Failed to load audit log";
        setError(message);
        setLoadError(message);
      } finally {
        if (abortRef.current === ac) {
          inFlightRef.current = false;
          setLoading(false);
        }
      }
    },
    [batchSize, fetchPage],
  );

  const loadMore = useCallback(async () => {
    if (inFlightRef.current || !cursorRef.current) return;
    const ac = new AbortController();
    abortRef.current = ac;
    inFlightRef.current = true;
    setLoading(true);
    setLoadError(null);
    try {
      const page = await fetchPage(appliedRef.current, gridRef.current, cursorRef.current, ac.signal);
      if (ac.signal.aborted) return;
      const seen = new Set(eventsRef.current.map(eventKey));
      const appended = page.events.filter((event) => !seen.has(eventKey(event)));
      const next = [...eventsRef.current, ...appended];
      eventsRef.current = next;
      cursorRef.current = page.nextCursor;
      scrolledPastFirstRef.current = true;
      setEvents(next);
      setHasMore(Boolean(page.nextCursor));
      if (page.total != null) setTotal(page.total);
      setTotalCapped(page.totalCapped);
    } catch (e: unknown) {
      if (isAbortError(e) || ac.signal.aborted) return;
      setLoadError(e instanceof Error ? e.message : "Failed to load more audit events");
    } finally {
      if (abortRef.current === ac) {
        inFlightRef.current = false;
        setLoading(false);
      }
    }
  }, [fetchPage]);

  const refreshHead = useCallback(async () => {
    if (inFlightRef.current) return;
    const ac = new AbortController();
    abortRef.current = ac;
    inFlightRef.current = true;
    try {
      const page = await fetchPage(appliedRef.current, gridRef.current, "", ac.signal);
      if (ac.signal.aborted) return;
      if (!scrolledPastFirstRef.current) {
        eventsRef.current = page.events;
        cursorRef.current = page.nextCursor;
        setEvents(page.events);
        setHasMore(Boolean(page.nextCursor));
      } else {
        const seen = new Set(eventsRef.current.map(eventKey));
        const fresh = page.events.filter((event) => !seen.has(eventKey(event)));
        if (fresh.length) {
          const next = [...fresh, ...eventsRef.current];
          eventsRef.current = next;
          setEvents(next);
        }
      }
      if (page.total != null) setTotal(page.total);
      setTotalCapped(page.totalCapped);
      setError(null);
    } catch (e: unknown) {
      if (isAbortError(e) || ac.signal.aborted) return;
      setError(e instanceof Error ? e.message : "Failed to load audit log");
    } finally {
      if (abortRef.current === ac) inFlightRef.current = false;
    }
  }, [fetchPage]);

  const applyQuery = useCallback(
    (query: TimeQuery) => {
      appliedRef.current = query;
      void loadFirst(query, gridRef.current, true);
    },
    [loadFirst],
  );

  useEffect(() => {
    applyQuery(DEFAULT_QUERY);
    return () => {
      abortRef.current?.abort();
    };
  }, [applyQuery]);

  useEffect(() => {
    let cancelled = false;
    api<DockedApp[]>("/apps/inventory/api/apps")
      .then((apps) => {
        if (cancelled) return;
        const ids = new Set(KNOWN_APP_IDS);
        for (const app of apps ?? []) {
          if (app.id) ids.add(app.id);
        }
        setAppOptions([...ids].sort((a, b) => a.localeCompare(b)));
      })
      .catch(() => {
        if (!cancelled) setAppOptions([...KNOWN_APP_IDS].sort((a, b) => a.localeCompare(b)));
      });
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    if (!autoRefresh) return;
    const id = window.setInterval(() => {
      void refreshHead();
    }, REFRESH_MS);
    return () => {
      window.clearInterval(id);
    };
  }, [autoRefresh, refreshHead]);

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
        {error && events.length === 0 ? <ErrorState message={error} /> : null}
        <DataGrid
          gridId="audit.events"
          density="compact"
          mode="server"
          batchSize={batchSize}
          toolbar={timeToolbar}
          exportCsv={{
            filename: "audit-events.csv",
            url: csvExportUrl(appliedRef.current, new Date()),
          }}
          columns={[
            {
              id: "timestamp",
              header: "Time",
              width: 260,
              filterable: false,
              value: "timestamp",
            },
            { id: "event_type", header: "Type", value: "event_type" },
            { id: "actor_username", header: "User", value: "actor_username" },
            {
              id: "app_id",
              header: "App",
              value: "app_id",
              filter: { type: "select", options: appOptions },
            },
            {
              id: "method",
              header: "Method",
              value: "method",
              cell: (e) =>
                e.method ? <Badge tone={httpMethodTone(e.method)}>{e.method}</Badge> : null,
            },
            { id: "path", header: "Path", value: "path" },
            {
              id: "status",
              header: "Status",
              value: "status",
              cell: (e) => <Badge tone={httpStatusTone(e.status)}>{e.status}</Badge>,
            },
            {
              id: "decision",
              header: "Decision",
              value: "decision",
              filter: { type: "select", options: ["allow", "deny"] },
              cell: (e) =>
                e.decision ? <Badge tone={decisionTone(e.decision)}>{e.decision}</Badge> : null,
            },
            { id: "deny_reason", header: "Deny", value: "deny_reason" },
            { id: "audit_note", header: "Note", value: "audit_note" },
          ]}
          rows={events}
          rowKey={(e) => eventKey(e)}
          server={{
            sorting: grid.sorting,
            filters: grid.filters,
            hasMore,
            loading,
            error: loadError,
            total,
            totalCapped,
            onChange: (next) => {
              gridRef.current = next;
              setGrid(next);
              void loadFirst(appliedRef.current, next, true);
            },
            onLoadMore: () => {
              void loadMore();
            },
            onRetry: () => {
              if (eventsRef.current.length === 0) {
                void loadFirst(appliedRef.current, gridRef.current, true);
              } else {
                void loadMore();
              }
            },
          }}
        />
      </Panel>
    </div>
  );
}
