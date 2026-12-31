import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DataGrid } from "./DataGrid";
import type { DataGridColumn } from "./types";

type Row = { id: string; name: string; email: string };

const columns: DataGridColumn<Row>[] = [
  { id: "name", header: "Name", value: "name" },
  { id: "email", header: "Email", value: "email" },
];

const rows: Row[] = [
  { id: "1", name: "admin", email: "admin@example.test" },
  { id: "2", name: "pat", email: "pat@example.test" },
];

async function openActions(_user?: ReturnType<typeof userEvent.setup>) {
  const header = (await screen.findAllByRole("columnheader"))[0];
  fireEvent.contextMenu(header);
  expect(await screen.findByRole("menu", { name: "Grid actions" })).toBeVisible();
}

describe("DataGrid", () => {
  beforeEach(() => {
    localStorage.clear();
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input);
        if (url.includes("/api/me/preferences/grid/") && (!init || init.method === "GET" || !init.method)) {
          return new Response("{}", { status: 404 });
        }
        return new Response(JSON.stringify({ ok: true }), { status: 200 });
      }),
    );
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("hides a column and persists visibility", async () => {
    const user = userEvent.setup();
    render(
      <DataGrid
        gridId="iam.users"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Email/ })).toBeVisible();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Columns" }));
    const email = screen.getByRole("button", { name: "Hide column Email" });
    expect(email).toHaveAttribute("aria-pressed", "true");
    await user.click(email);
    expect(screen.queryByRole("columnheader", { name: /Email/ })).toBeNull();
    expect(screen.getByRole("button", { name: "Show column Email" })).toHaveAttribute(
      "aria-pressed",
      "false",
    );
    await waitFor(() => {
      const cached = JSON.parse(localStorage.getItem("gatedock.grid.iam.users") || "{}");
      expect(cached.columnVisibility?.email).toBe(false);
      expect(cached.columnPinning).toBeUndefined();
    });
  });

  it("does not show Export CSV unless exportCsv is set", async () => {
    const user = userEvent.setup();
    const { rerender } = render(
      <DataGrid gridId="iam.users" columns={columns} rows={rows} rowKey={(r) => r.id} />,
    );
    expect(await screen.findByRole("columnheader", { name: /Name/ })).toBeVisible();
    await openActions(user);
    expect(screen.queryByRole("menuitem", { name: "Export CSV" })).toBeNull();
    await user.keyboard("{Escape}");
    rerender(
      <DataGrid
        gridId="iam.users"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
        exportCsv
      />,
    );
    await openActions(user);
    expect(screen.getByRole("menuitem", { name: "Export CSV" })).toBeVisible();
  });

  it("hides opted-out menu items and the header menu when nothing is enabled", async () => {
    const user = userEvent.setup();
    const { rerender } = render(
      <DataGrid
        gridId="iam.users"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
        features={{ columnChooser: false, filters: false, reorder: false }}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Name/ })).toBeVisible();
    expect(screen.queryByLabelText("Filter Name")).toBeNull();
    expect(screen.queryByRole("button", { name: /Reorder Name/ })).toBeNull();
    await openActions(user);
    expect(screen.queryByRole("menuitem", { name: "Columns" })).toBeNull();
    expect(screen.getByRole("menuitem", { name: "Reset columns" })).toBeVisible();
    await user.keyboard("{Escape}");
    rerender(
      <DataGrid
        gridId="iam.users"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
        features={{
          columnChooser: false,
          resize: false,
          reorder: false,
          filters: false,
        }}
      />,
    );
    expect(screen.queryByRole("button", { name: "Grid actions" })).toBeNull();
    fireEvent.contextMenu(screen.getByRole("columnheader", { name: /Name/ }));
    expect(screen.queryByRole("menu", { name: "Grid actions" })).toBeNull();
  });

  it("opens the actions menu from the header row and closes it with Escape", async () => {
    const user = userEvent.setup();
    render(
      <DataGrid
        gridId="iam.users"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
      />,
    );
    const header = await screen.findByRole("columnheader", { name: /Name/ });
    expect(screen.queryByRole("button", { name: "Grid actions" })).toBeNull();
    expect(header).toHaveAttribute("title", "Right-click for table options");
    expect(header).toHaveAttribute("tabindex", "0");
    expect(header.closest("tr")).toHaveAttribute("aria-haspopup", "menu");
    expect(screen.getByText("Press Shift+F10 for table options")).toBeInTheDocument();
    fireEvent.contextMenu(header.closest("tr") ?? header);
    const menu = await screen.findByRole("menu", { name: "Grid actions" });
    expect(menu).toBeVisible();
    expect(document.querySelector("[data-grid-id='iam.users']")?.contains(menu)).toBe(false);
    expect(menu.parentElement).toBe(document.body);
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("menu", { name: "Grid actions" })).toBeNull();
    expect(header).toHaveFocus();
    header.focus();
    fireEvent.keyDown(header, { key: "F10", shiftKey: true });
    expect(await screen.findByRole("menu", { name: "Grid actions" })).toBeVisible();
    expect(screen.getByRole("menuitem", { name: "Columns" })).toHaveFocus();
    await user.keyboard("{ArrowDown}");
    expect(screen.getByRole("menuitem", { name: "Show filters" })).toHaveFocus();
    await user.keyboard("{Escape}");
    expect(header).toHaveFocus();
    fireEvent.keyDown(header, { key: "ContextMenu" });
    expect(await screen.findByRole("menu", { name: "Grid actions" })).toBeVisible();
  });

  it("keeps headers and filters when no rows match", async () => {
    const user = userEvent.setup();
    render(
      <DataGrid
        gridId="iam.users"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Name/ })).toBeVisible();
    expect(screen.queryByLabelText("Filter Name")).toBeNull();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Show filters" }));
    await user.type(screen.getByLabelText("Filter Name"), "nobody");
    expect(screen.getByText("No matching rows")).toBeVisible();
    expect(screen.queryByRole("button", { name: "Clear filters" })).toBeNull();
    expect(screen.getByRole("columnheader", { name: /Name/ })).toBeVisible();
    expect(screen.getByLabelText("Filter Name")).toBeVisible();
    expect(screen.queryByRole("button", { name: "Grid actions" })).toBeNull();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Columns" }));
    expect(screen.getByRole("group", { name: "Visible columns" })).toBeVisible();
    await user.keyboard("{Escape}");
    await user.clear(screen.getByLabelText("Filter Name"));
    expect(screen.queryByText("No matching rows")).toBeNull();
    expect(screen.getByRole("cell", { name: "admin" })).toBeVisible();
    expect(screen.getByLabelText("Filter Name")).toHaveValue("");
  });

  it("renders value as text when cell is omitted, including Dates and null", async () => {
    type Dated = { id: string; when: Date; note: string | null };
    const dated: DataGridColumn<Dated>[] = [
      { id: "when", header: "When", value: "when" },
      { id: "note", header: "Note", value: "note" },
    ];
    render(
      <DataGrid
        gridId="iam.users"
        columns={dated}
        rows={[{ id: "1", when: new Date("2026-01-02T03:04:05.000Z"), note: null }]}
        rowKey={(r) => r.id}
      />,
    );
    expect(await screen.findByRole("cell", { name: "2026-01-02T03:04:05.000Z" })).toBeVisible();
    const noteCell = screen.getAllByRole("cell")[1];
    expect(noteCell).toHaveTextContent("");
  });

  it("sorts numbers by numeric value", async () => {
    type Counted = { id: string; status: number };
    const counted: DataGridColumn<Counted>[] = [
      { id: "status", header: "Status", value: "status" },
    ];
    const user = userEvent.setup();
    render(
      <DataGrid
        gridId="iam.users"
        columns={counted}
        rows={[
          { id: "1", status: 10 },
          { id: "2", status: 2 },
          { id: "3", status: 9 },
        ]}
        rowKey={(r) => r.id}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Status/ })).toBeVisible();
    await user.click(screen.getByText("Status"));
    expect(screen.getByRole("columnheader", { name: /Status/ })).toHaveTextContent("↓");
    const cells = screen.getAllByRole("cell").map((cell) => cell.textContent);
    expect(cells).toEqual(["10", "9", "2"]);
  });

  it("hides a column marked hidden until the user shows it", async () => {
    const user = userEvent.setup();
    render(
      <DataGrid
        gridId="iam.users"
        columns={[
          { id: "name", header: "Name", value: "name" },
          { id: "email", header: "Email", value: "email", hidden: true },
        ]}
        rows={rows}
        rowKey={(r) => r.id}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Name/ })).toBeVisible();
    expect(screen.queryByRole("columnheader", { name: /Email/ })).toBeNull();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Columns" }));
    await user.click(screen.getByRole("button", { name: "Show column Email" }));
    expect(screen.getByRole("columnheader", { name: /Email/ })).toBeVisible();
  });

  it("toggles a column chip with the keyboard and keeps the last column visible", async () => {
    const user = userEvent.setup();
    render(
      <DataGrid
        gridId="iam.users"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Email/ })).toBeVisible();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Columns" }));
    const email = screen.getByRole("button", { name: "Hide column Email" });
    email.focus();
    await user.keyboard(" ");
    expect(screen.queryByRole("columnheader", { name: /Email/ })).toBeNull();
    const name = screen.getByRole("button", { name: "Hide column Name" });
    expect(name).toHaveAttribute("aria-pressed", "true");
    expect(name).toHaveAttribute("aria-disabled", "true");
    expect(name).toHaveAttribute("title", "At least one column must stay visible");
    name.focus();
    await user.keyboard("{Enter}");
    expect(screen.getByRole("columnheader", { name: /Name/ })).toBeVisible();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("menu", { name: "Grid actions" })).toBeNull();
    expect(screen.getByRole("columnheader", { name: /Name/ })).toHaveFocus();
  });

  it("lets saved prefs override a hidden default", async () => {
    localStorage.setItem(
      "gatedock.grid.iam.users",
      JSON.stringify({ columnVisibility: { email: true } }),
    );
    render(
      <DataGrid
        gridId="iam.users"
        columns={[
          { id: "name", header: "Name", value: "name" },
          { id: "email", header: "Email", value: "email", hidden: true },
        ]}
        rows={rows}
        rowKey={(r) => r.id}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Email/ })).toBeVisible();
  });

  it("honors per-column sortable and filterable, and grid-level flags win", async () => {
    const user = userEvent.setup();
    const { rerender } = render(
      <DataGrid
        gridId="iam.users"
        columns={[
          { id: "name", header: "Name", value: "name" },
          { id: "email", header: "Email", value: "email", sortable: false, filterable: false },
        ]}
        rows={rows}
        rowKey={(r) => r.id}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Email/ })).toBeVisible();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Show filters" }));
    expect(screen.getByLabelText("Filter Name")).toBeVisible();
    expect(screen.queryByLabelText("Filter Email")).toBeNull();
    await user.keyboard("{Escape}");
    await user.click(screen.getByText("Email"));
    expect(screen.getByRole("columnheader", { name: /Email/ })).not.toHaveTextContent("↑");
    rerender(
      <DataGrid
        gridId="iam.users"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
        features={{ sorting: false, filters: false }}
      />,
    );
    expect(screen.queryByLabelText("Filter Name")).toBeNull();
    await user.click(screen.getByText("Name"));
    expect(screen.getByRole("columnheader", { name: /Name/ })).not.toHaveTextContent("↑");
  });

  it("does not show a row-height toggle", async () => {
    render(
      <DataGrid
        gridId="audit.events"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
        density="compact"
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Name/ })).toBeVisible();
    expect(screen.queryByRole("button", { name: /compact|comfortable|row height/i })).toBeNull();
    expect(document.querySelector(".gd-grid-compact")).toBeTruthy();
  });

  it("hides filters by default and restores defaults when hidden again", async () => {
    const user = userEvent.setup();
    render(
      <DataGrid gridId="iam.users" columns={columns} rows={rows} rowKey={(r) => r.id} />,
    );
    expect(await screen.findByRole("columnheader", { name: /Name/ })).toBeVisible();
    expect(screen.queryByLabelText("Filter Name")).toBeNull();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Show filters" }));
    await user.type(screen.getByLabelText("Filter Name"), "pat");
    expect(screen.queryByRole("cell", { name: "admin" })).toBeNull();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Hide filters" }));
    expect(screen.queryByLabelText("Filter Name")).toBeNull();
    expect(screen.getByRole("cell", { name: "admin" })).toBeVisible();
    await waitFor(() => {
      const cached = JSON.parse(localStorage.getItem("gatedock.grid.iam.users") || "{}");
      expect(cached.filtersVisible).toBe(false);
    });
  });

  it("keeps the filter row visible when the parent re-renders new column objects", async () => {
    const user = userEvent.setup();
    const { rerender } = render(
      <DataGrid gridId="audit.events" columns={[...columns]} rows={rows} rowKey={(r) => r.id} />,
    );
    expect(await screen.findByRole("columnheader", { name: /Name/ })).toBeVisible();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Show filters" }));
    expect(screen.getByLabelText("Filter Name")).toBeVisible();
    rerender(
      <DataGrid gridId="audit.events" columns={[...columns]} rows={rows} rowKey={(r) => r.id} />,
    );
    expect(screen.getByLabelText("Filter Name")).toBeVisible();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Hide filters" }));
    rerender(
      <DataGrid gridId="audit.events" columns={[...columns]} rows={rows} rowKey={(r) => r.id} />,
    );
    expect(screen.queryByLabelText("Filter Name")).toBeNull();
  });

  it("uses a select filter with Any and exact matches", async () => {
    const user = userEvent.setup();
    render(
      <DataGrid
        gridId="iam.users"
        columns={[
          { id: "name", header: "Name", value: "name" },
          {
            id: "email",
            header: "Email",
            value: "email",
            filter: { type: "select" },
          },
        ]}
        rows={rows}
        rowKey={(r) => r.id}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Email/ })).toBeVisible();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Show filters" }));
    const select = screen.getByLabelText("Filter Email");
    expect(select).toHaveDisplayValue("Any");
    await user.selectOptions(select, "pat@example.test");
    expect(screen.getByRole("cell", { name: "pat" })).toBeVisible();
    expect(screen.queryByRole("cell", { name: "admin" })).toBeNull();
    await user.selectOptions(select, "");
    expect(screen.getByRole("cell", { name: "admin" })).toBeVisible();
  });

  it("renders grouped select filter options", async () => {
    const user = userEvent.setup();
    render(
      <DataGrid
        gridId="audit.channel"
        columns={[
          { id: "name", header: "Name", value: "name" },
          {
            id: "email",
            header: "Channel",
            value: "email",
            filter: {
              type: "select",
              options: [
                { value: "web", label: "Web", group: "Channels" },
                { value: "api", label: "API", group: "Channels" },
                { value: "direct", label: "direct", group: "Other" },
              ],
            },
          },
        ]}
        rows={rows}
        rowKey={(r) => r.id}
      />,
    );
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Show filters" }));
    const select = screen.getByLabelText("Filter Channel");
    expect(select.querySelector("optgroup[label='Channels']")).not.toBeNull();
    expect(select.querySelector("option[value='web']")).toHaveTextContent("Web");
  });

  it("loads select options from loadOptions and reloads when optionsKey changes", async () => {
    const user = userEvent.setup();
    const loadOptions = vi.fn(async () => ["GET", "POST"]);
    const { rerender } = render(
      <DataGrid
        gridId="audit.events"
        mode="server"
        columns={[
          {
            id: "method",
            header: "Method",
            value: "name",
            filter: { type: "select", loadOptions, optionsKey: "15m" },
          },
        ]}
        rows={rows}
        rowKey={(r) => r.id}
        server={{
          sorting: null,
          filters: {},
          hasMore: false,
          loading: false,
          onChange: () => undefined,
          onLoadMore: () => undefined,
        }}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Method/ })).toBeVisible();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Show filters" }));
    const select = screen.getByLabelText("Filter Method");
    expect(select).toHaveDisplayValue("Any");
    await waitFor(() => {
      expect(select).toHaveTextContent("POST");
    });
    expect(loadOptions).toHaveBeenCalledTimes(1);
    loadOptions.mockResolvedValueOnce(["PUT"]);
    rerender(
      <DataGrid
        gridId="audit.events"
        mode="server"
        columns={[
          {
            id: "method",
            header: "Method",
            value: "name",
            filter: { type: "select", loadOptions, optionsKey: "5m" },
          },
        ]}
        rows={rows}
        rowKey={(r) => r.id}
        server={{
          sorting: null,
          filters: {},
          hasMore: false,
          loading: false,
          onChange: () => undefined,
          onLoadMore: () => undefined,
        }}
      />,
    );
    await waitFor(() => {
      expect(screen.getByLabelText("Filter Method")).toHaveTextContent("PUT");
    });
    expect(screen.getByLabelText("Filter Method")).not.toHaveTextContent("POST");
    expect(loadOptions).toHaveBeenCalledTimes(2);
  });

  it("asks for the next server batch near the end of the list", async () => {
    const onLoadMore = vi.fn();
    const many = Array.from({ length: 30 }, (_, i) => ({
      id: String(i),
      name: `user-${i}`,
      email: `user-${i}@example.test`,
    }));
    render(
      <DataGrid
        gridId="audit.events"
        columns={columns}
        rows={many}
        rowKey={(r) => r.id}
        mode="server"
        maxHeight={120}
        server={{
          sorting: null,
          filters: {},
          hasMore: true,
          loading: false,
          total: 60,
          onChange: () => undefined,
          onLoadMore,
        }}
      />,
    );
    expect(await screen.findByText("Showing 30 of 60")).toBeVisible();
    await waitFor(() => {
      expect(onLoadMore).toHaveBeenCalled();
    });
  });

  it("filters client rows with date presets and restores the default when filters hide", async () => {
    const user = userEvent.setup();
    const now = Date.now();
    type Dated = { id: string; name: string; when: Date };
    const datedRows: Dated[] = [
      { id: "1", name: "recent", when: new Date(now - 2 * 60 * 1000) },
      { id: "2", name: "older", when: new Date(now - 40 * 60 * 1000) },
    ];
    render(
      <DataGrid
        gridId="audit.events"
        columns={[
          { id: "name", header: "Name", value: "name" },
          {
            id: "when",
            header: "Time",
            value: "when",
            filter: { type: "date", default: "15m" },
          },
        ]}
        rows={datedRows}
        rowKey={(r) => r.id}
      />,
    );
    expect(await screen.findByRole("cell", { name: "recent" })).toBeVisible();
    expect(screen.queryByRole("cell", { name: "older" })).toBeNull();
    expect(screen.getByText("Last 15m")).toBeVisible();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Show filters" }));
    const select = screen.getByLabelText("Filter Time");
    expect(select).toHaveDisplayValue("Last 15m");
    expect(screen.queryByText("Last 15m", { selector: ".gd-grid-date-indicator" })).toBeNull();
    await user.selectOptions(select, "all");
    expect(screen.getByRole("cell", { name: "older" })).toBeVisible();
    await user.selectOptions(select, "1h");
    expect(screen.getByRole("cell", { name: "older" })).toBeVisible();
    await user.selectOptions(select, "5m");
    expect(screen.queryByRole("cell", { name: "older" })).toBeNull();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Hide filters" }));
    expect(screen.queryByLabelText("Filter Time")).toBeNull();
    expect(screen.getByText("Last 15m")).toBeVisible();
    expect(screen.queryByRole("cell", { name: "older" })).toBeNull();
    expect(screen.getByRole("cell", { name: "recent" })).toBeVisible();
  });

  it("opens an accessible Range dialog and rejects an inverted range", async () => {
    const user = userEvent.setup();
    render(
      <DataGrid
        gridId="audit.events"
        columns={[
          { id: "name", header: "Name", value: "name" },
          { id: "when", header: "Time", value: "when", filter: { type: "date" } },
        ]}
        rows={[{ id: "1", name: "admin", when: new Date("2026-12-29T14:10:00") }]}
        rowKey={(r) => r.id}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Time/ })).toBeVisible();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Show filters" }));
    const select = screen.getByLabelText("Filter Time");
    await user.selectOptions(select, "__range__");
    const dialog = await screen.findByRole("dialog", { name: "Time range" });
    expect(dialog).toHaveAttribute("aria-modal", "true");
    const grid = document.querySelector("[data-grid-id='audit.events']");
    expect(grid?.contains(dialog)).toBe(false);
    expect(dialog.closest(".gd-grid-dialog-backdrop")?.parentElement).toBe(document.body);
    fireEvent.change(screen.getByLabelText("Start"), { target: { value: "2026-12-29T15:30" } });
    fireEvent.change(screen.getByLabelText("End"), { target: { value: "2026-12-29T14:00" } });
    await user.click(screen.getByRole("button", { name: "Apply" }));
    expect(screen.getByRole("alert")).toHaveTextContent(
      "Start time must be before or equal to end time",
    );
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog", { name: "Time range" })).toBeNull();
    expect(select).toHaveFocus();
    await user.selectOptions(select, "__range__");
    fireEvent.change(screen.getByLabelText("Start"), { target: { value: "2026-12-29T14:00" } });
    fireEvent.change(screen.getByLabelText("End"), { target: { value: "2026-12-29T15:30" } });
    await user.click(screen.getByRole("button", { name: "Apply" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(select).toHaveDisplayValue("Dec 29 14:00 – 15:30");
    expect(screen.getByRole("cell", { name: "admin" })).toBeVisible();
  });

  it("passes since and until from the server date filter", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    render(
      <DataGrid
        gridId="audit.events"
        columns={[
          { id: "name", header: "Name", value: "name" },
          {
            id: "when",
            header: "Time",
            value: "when",
            filter: { type: "date", default: "15m" },
          },
        ]}
        rows={[{ id: "1", name: "admin", when: new Date() }]}
        rowKey={(r) => r.id}
        mode="server"
        server={{
          sorting: null,
          filters: { when: "15m" },
          hasMore: false,
          loading: false,
          onChange,
          onLoadMore: () => undefined,
        }}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Time/ })).toBeVisible();
    expect(screen.getByText("Last 15m")).toBeVisible();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Show filters" }));
    await user.selectOptions(screen.getByLabelText("Filter Time"), "all");
    expect(onChange).toHaveBeenCalled();
    const last = onChange.mock.calls.at(-1)?.[0] as { filters: Record<string, string>; since?: string };
    expect(last.filters.when).toBe("all");
    expect(last.since).toBeUndefined();
  });

  it("selects visible rows and keeps selection across a filter", async () => {
    const user = userEvent.setup();
    const onRowClick = vi.fn();
    function Harness() {
      const [selected, setSelected] = useState<string[]>([]);
      const [queryRows, setQueryRows] = useState(rows);
      return (
        <div>
          <button type="button" onClick={() => setQueryRows(rows.filter((row) => row.name === "admin"))}>
            Only admin
          </button>
          <button type="button" onClick={() => setQueryRows(rows)}>
            All rows
          </button>
          <p>{selected.join(",")}</p>
          <DataGrid
            gridId="iam.select"
            columns={columns}
            rows={queryRows}
            rowKey={(r) => r.id}
            selectable
            selectedIds={selected}
            onSelectedIdsChange={setSelected}
            onRowClick={onRowClick}
            features={{ virtualize: false }}
          />
        </div>
      );
    }
    render(<Harness />);
    expect(await screen.findByRole("checkbox", { name: "Select all visible rows" })).toBeVisible();
    await user.click(screen.getByRole("checkbox", { name: "Select row 2" }));
    expect(screen.getByText("2")).toBeVisible();
    expect(onRowClick).not.toHaveBeenCalled();

    await user.click(screen.getByRole("button", { name: "Only admin" }));
    expect(screen.queryByRole("checkbox", { name: "Select row 2" })).toBeNull();
    expect(screen.getByText("2")).toBeVisible();

    await user.click(screen.getByRole("checkbox", { name: "Select all visible rows" }));
    expect(screen.getByText("2,1")).toBeVisible();

    await user.click(screen.getByRole("button", { name: "All rows" }));
    expect(screen.getByRole("checkbox", { name: "Select row 2" })).toBeChecked();
    expect(screen.getByRole("checkbox", { name: "Select row 1" })).toBeChecked();

    await user.click(screen.getByRole("checkbox", { name: "Select all visible rows" }));
    expect(screen.getByText("", { selector: "p" })).toBeVisible();
    expect(onRowClick).not.toHaveBeenCalled();
  });

  it("does not render checkboxes unless selectable is set", async () => {
    render(<DataGrid gridId="iam.users" columns={columns} rows={rows} rowKey={(r) => r.id} />);
    expect(await screen.findByRole("columnheader", { name: /Name/ })).toBeVisible();
    expect(screen.queryByRole("checkbox")).toBeNull();
  });
});
