import { useCallback, useEffect, useRef, useState } from "react";
import {
  Badge,
  DataGrid,
  DEFAULT_BATCH_SIZE,
  DEFAULT_DATE_PRESETS,
  dateFilterQuery,
  httpMethodTone,
  httpStatusTone,
  resolveDateFilter,
  type BadgeTone,
  type DataGridSelectOption,
  type DataGridServerQuery,
  type DataGridSort,
} from "@gatedock/ui";
import type { AuditEvent, DockedApp } from "../types";
import { api } from "../api";
import { PageHeader } from "../shared/PageHeader";
import { Button } from "../shared/Button";
import { ErrorState } from "../shared/ErrorState";
import { Panel } from "../shared/Panel";

const REFRESH_MS = 5000;
const KNOWN_APP_IDS = ["iam", "inventory", "audit", "apidocs", "console", "auth", "mcp"];
const TIME_FILTER = resolveDateFilter({ type: "date", default: "15m" });

type GridQuery = {
  sorting: DataGridSort | null;
  filters: Record<string, string>;
  since?: string;
  until?: string;
};

const DEFAULT_GRID: GridQuery = {
  sorting: { id: "timestamp", desc: true },
  filters: { timestamp: "15m" },
};

type AuditPage = {
  events: AuditEvent[];
  next_cursor: string;
  total?: number;
  total_capped?: boolean;
};

function isAbortError(err: unknown): boolean {
  return err instanceof Error && err.name === "AbortError";
}

function timeBounds(grid: GridQuery, now: Date): { since?: string; until?: string } {
  return dateFilterQuery(grid.filters.timestamp ?? "15m", TIME_FILTER, now);
}

function buildEventsPath(
  grid: GridQuery,
  now: Date,
  cursor: string,
  batchSize: number,
): string {
  const q = new URLSearchParams();
  const bounds = timeBounds(grid, now);
  if (bounds.since) q.set("since", bounds.since);
  if (bounds.until) q.set("until", bounds.until);
  q.set("limit", String(batchSize));
  if (cursor) q.set("cursor", cursor);
  if (grid.sorting) {
    q.set("sort", grid.sorting.id);
    q.set("order", grid.sorting.desc ? "desc" : "asc");
  }
  for (const [key, value] of Object.entries(grid.filters)) {
    if (!value || key === "timestamp") continue;
    if (key === "status") {
      q.set("status_class", value);
      continue;
    }
    q.set(key, value);
  }
  return `/apps/audit/api/events?${q.toString()}`;
}

function buildFacetsPath(grid: GridQuery, now: Date, field: string): string {
  const q = new URLSearchParams();
  q.set("field", field);
  const bounds = timeBounds(grid, now);
  if (bounds.since) q.set("since", bounds.since);
  if (bounds.until) q.set("until", bounds.until);
  for (const [key, value] of Object.entries(grid.filters)) {
    if (!value || key === "timestamp" || key === field) continue;
    if (key === "status") {
      q.set("status_class", value);
      continue;
    }
    q.set(key, value);
  }
  return `/apps/audit/api/events/facets?${q.toString()}`;
}

function facetKey(grid: GridQuery, field: string): string {
  const others = Object.entries(grid.filters)
    .filter(([key, value]) => value && key !== field)
    .sort(([left], [right]) => left.localeCompare(right))
    .map(([key, value]) => `${key}=${value}`)
    .join("&");
  return `${grid.filters.timestamp ?? "15m"}|${grid.since ?? ""}|${grid.until ?? ""}|${others}`;
}

const CHANNEL_LABELS: Record<string, string> = {
  web: "Web",
  api: "API",
  app: "App",
  mcp: "MCP",
  system: "System",
};

function formatChannel(channel: string | undefined): string {
  if (!channel) return "";
  return CHANNEL_LABELS[channel] ?? channel;
}

function channelFilterOptions(values: string[]): DataGridSelectOption[] {
  const options: DataGridSelectOption[] = [];
  for (const value of ["web", "api", "app", "mcp", "system"]) {
    if (values.includes(value)) {
      options.push({ value, label: CHANNEL_LABELS[value] });
    }
  }
  for (const value of values) {
    if (CHANNEL_LABELS[value]) continue;
    options.push({ value, label: formatChannel(value) });
  }
  return options;
}

function formatConsole(consoleId: string | undefined, names: Record<string, string>): string {
  if (!consoleId) return "";
  if (consoleId === "direct") return "direct";
  return names[consoleId] || consoleId;
}

function consoleFilterOptions(
  values: string[],
  names: Record<string, string>,
): DataGridSelectOption[] {
  const options: DataGridSelectOption[] = [];
  if (values.includes("direct")) {
    options.push({ value: "direct", label: "direct" });
  }
  for (const value of values) {
    if (value === "direct") continue;
    options.push({ value, label: formatConsole(value, names) });
  }
  return options;
}

function principalTypeFilterOptions(values: string[]): DataGridSelectOption[] {
  const options: DataGridSelectOption[] = [];
  if (values.includes("user") || values.includes("pat")) {
    options.push({ value: "user,pat", label: "User" });
  }
  if (values.includes("service") || values.includes("service_account")) {
    options.push({ value: "service", label: "Service Account" });
  }
  if (values.includes("anonymous")) {
    options.push({ value: "anonymous", label: "Anonymous" });
  }
  if (values.includes("app")) {
    options.push({ value: "app", label: "App" });
  }
  for (const value of values) {
    if (["user", "pat", "service", "service_account", "anonymous", "app"].includes(value)) continue;
    options.push({ value, label: value });
  }
  return options;
}

function csvExportUrl(): string {
  return "/apps/audit/api/events.csv";
}

function eventKey(event: AuditEvent): string {
  return String(event.id ?? `${event.timestamp}:${event.path}:${event.audit_note ?? ""}`);
}

function outcomeTone(outcome: string) {
  if (outcome === "allow") return "success" as const;
  if (outcome === "deny") return "danger" as const;
  if (outcome === "error") return "warning" as const;
  return "neutral" as const;
}

/** Principal type badges. Add a future App caller with one map entry. */
const PRINCIPAL_TYPE_BADGES: Record<string, { label: string; tone: BadgeTone }> = {
  user: { label: "User", tone: "info" },
  pat: { label: "User", tone: "info" },
  service: { label: "Service Account", tone: "neutral" },
  service_account: { label: "Service Account", tone: "neutral" },
  anonymous: { label: "Anonymous", tone: "warning" },
  app: { label: "App", tone: "neutral" },
};

function principalTypeBadge(callerType: string | undefined) {
  if (!callerType) return null;
  return PRINCIPAL_TYPE_BADGES[callerType] ?? null;
}

function shortTokenId(tokenId: string | undefined): string {
  if (!tokenId) return "";
  return tokenId.length > 12 ? tokenId.slice(0, 12) : tokenId;
}

function RefreshIcon() {
  return (
    <svg
      viewBox="0 0 24 24"
      width="14"
      height="14"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8" />
      <path d="M21 3v5h-5" />
      <path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16" />
      <path d="M8 16H3v5" />
    </svg>
  );
}

/** Audit Log Viewer. Column filters, including Time, run on the server. */
export function AuditApp({ batchSize = DEFAULT_BATCH_SIZE }: { batchSize?: number }) {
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
  const [consoleNames, setConsoleNames] = useState<Record<string, string>>({});

  const gridRef = useRef<GridQuery>(DEFAULT_GRID);
  const eventsRef = useRef<AuditEvent[]>([]);
  const cursorRef = useRef("");
  const abortRef = useRef<AbortController | null>(null);
  const inFlightRef = useRef(false);
  const scrolledPastFirstRef = useRef(false);

  const fetchPage = useCallback(
    async (nextGrid: GridQuery, cursor: string, signal: AbortSignal) => {
      const res = await fetch(buildEventsPath(nextGrid, new Date(), cursor, batchSize), {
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
    async (nextGrid: GridQuery, replaceInFlight: boolean) => {
      if (inFlightRef.current && !replaceInFlight) return;
      if (replaceInFlight) abortRef.current?.abort();
      const ac = new AbortController();
      abortRef.current = ac;
      inFlightRef.current = true;
      setLoading(true);
      setLoadError(null);
      try {
        const page = await fetchPage(nextGrid, "", ac.signal);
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
    [fetchPage],
  );

  const loadFacetValues = useCallback(async (field: string) => {
    const res = await fetch(buildFacetsPath(gridRef.current, new Date(), field), {
      credentials: "same-origin",
      headers: { Accept: "application/json" },
    });
    if (!res.ok) {
      throw new Error((await res.text()) || res.statusText);
    }
    const body = (await res.json()) as { values?: string[] };
    return body.values ?? [];
  }, []);

  const loadMethodOptions = useCallback(async () => loadFacetValues("method"), [loadFacetValues]);
  const loadChannelOptions = useCallback(
    async () => channelFilterOptions(await loadFacetValues("channel")),
    [loadFacetValues],
  );
  const loadConsoleOptions = useCallback(
    async () => consoleFilterOptions(await loadFacetValues("console"), consoleNames),
    [loadFacetValues, consoleNames],
  );
  const loadPrincipalTypeOptions = useCallback(
    async () => principalTypeFilterOptions(await loadFacetValues("caller_type")),
    [loadFacetValues],
  );

  const loadMore = useCallback(async () => {
    if (inFlightRef.current || !cursorRef.current) return;
    const ac = new AbortController();
    abortRef.current = ac;
    inFlightRef.current = true;
    setLoading(true);
    setLoadError(null);
    try {
      const page = await fetchPage(gridRef.current, cursorRef.current, ac.signal);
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
      const page = await fetchPage(gridRef.current, "", ac.signal);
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

  useEffect(() => {
    void loadFirst(DEFAULT_GRID, true);
    return () => {
      abortRef.current?.abort();
    };
  }, [loadFirst]);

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
    api<{ id: string; display_name?: string }[]>("/apps/inventory/api/consoles")
      .then((consoles) => {
        if (cancelled) return;
        const names: Record<string, string> = {};
        for (const item of consoles ?? []) {
          if (item.id) names[item.id] = item.display_name?.trim() || item.id;
        }
        setConsoleNames(names);
      })
      .catch(() => {
        if (!cancelled) setConsoleNames({});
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
    <div className="gd-audit-toolbar">
      <Button
        className="gd-audit-refresh"
        aria-label="Refresh"
        onClick={() => {
          void loadFirst(gridRef.current, true);
        }}
      >
        <RefreshIcon />
        Refresh
      </Button>
      <button
        type="button"
        className="gd-switch"
        role="switch"
        aria-checked={autoRefresh}
        onClick={() => setAutoRefresh((on) => !on)}
      >
        <span className="gd-switch-track" aria-hidden="true">
          <span className="gd-switch-thumb" />
        </span>
        Auto refresh
      </button>
    </div>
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
            url: csvExportUrl(),
          }}
          columns={[
            {
              id: "timestamp",
              header: "Time",
              width: 260,
              value: "timestamp",
              filter: {
                type: "date",
                presets: DEFAULT_DATE_PRESETS,
                range: true,
                default: "15m",
              },
            },
            {
              id: "channel",
              header: "Channel",
              width: 220,
              value: (e) => formatChannel(e.channel),
              filter: {
                type: "select",
                loadOptions: loadChannelOptions,
                optionsKey: facetKey(grid, "channel"),
              },
              cell: (e) => formatChannel(e.channel) || null,
            },
            {
              id: "console",
              header: "Console",
              width: 180,
              value: (e) => formatConsole(e.console, consoleNames),
              filter: {
                type: "select",
                loadOptions: loadConsoleOptions,
                optionsKey: `${facetKey(grid, "console")}|${Object.keys(consoleNames).sort().join(",")}`,
              },
              cell: (e) => formatConsole(e.console, consoleNames) || null,
            },
            {
              id: "caller_type",
              header: "Principal Type",
              value: "caller_type",
              filter: {
                type: "select",
                loadOptions: loadPrincipalTypeOptions,
                optionsKey: facetKey(grid, "caller_type"),
              },
              cell: (e) => {
                const badge = principalTypeBadge(e.caller_type);
                return badge ? <Badge tone={badge.tone}>{badge.label}</Badge> : e.caller_type || null;
              },
            },
            {
              id: "actor_username",
              header: "Principal",
              value: "actor_username",
            },
            { id: "source_ip", header: "IP", value: "source_ip" },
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
              filter: {
                type: "select",
                loadOptions: loadMethodOptions,
                optionsKey: facetKey(grid, "method"),
              },
              cell: (e) =>
                e.method ? <Badge tone={httpMethodTone(e.method)}>{e.method}</Badge> : null,
            },
            { id: "path", header: "Path", value: "path" },
            {
              id: "status",
              header: "Status",
              value: "status",
              filter: { type: "select", options: ["2xx", "3xx", "4xx", "5xx"] },
              cell: (e) => <Badge tone={httpStatusTone(e.status)}>{e.status}</Badge>,
            },
            {
              id: "outcome",
              header: "Outcome",
              value: "outcome",
              filter: { type: "select", options: ["allow", "deny", "error"] },
              cell: (e) =>
                e.outcome ? <Badge tone={outcomeTone(e.outcome)}>{e.outcome}</Badge> : null,
            },
            { id: "audit_note", header: "Note", value: "audit_note" },
            {
              id: "event_type",
              header: "Type",
              value: "event_type",
              hidden: true,
              filter: { type: "select", options: ["request", "iam", "auth"] },
            },
            {
              id: "token_id",
              header: "Token",
              value: "token_id",
              hidden: true,
              cell: (e) =>
                e.token_id ? (
                  <span className="gd-audit-token" title={e.token_id}>
                    {shortTokenId(e.token_id)}
                  </span>
                ) : null,
            },
            {
              id: "on_behalf_of",
              header: "On behalf of",
              value: "on_behalf_of",
              hidden: true,
            },
          ]}
          rows={events}
          rowKey={(e) => eventKey(e)}
          server={{
            sorting: grid.sorting,
            filters: grid.filters,
            since: grid.since,
            until: grid.until,
            hasMore,
            loading,
            error: loadError,
            total,
            totalCapped,
            onChange: (next: DataGridServerQuery) => {
              gridRef.current = next;
              setGrid(next);
              void loadFirst(next, true);
            },
            onLoadMore: () => {
              void loadMore();
            },
            onRetry: () => {
              if (eventsRef.current.length === 0) {
                void loadFirst(gridRef.current, true);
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
