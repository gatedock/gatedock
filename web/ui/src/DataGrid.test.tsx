import { fireEvent, render, screen, waitFor } from "@testing-library/react";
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

async function openActions(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole("button", { name: "Grid actions" }));
  expect(await screen.findByRole("menu", { name: "Grid actions" })).toBeVisible();
}

describe("DataGrid", () => {
  beforeEach(() => {
    localStorage.clear();
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input);
        if (url.includes("/api/me/prefs/") && (!init || init.method === "GET" || !init.method)) {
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

  it("hides opted-out menu items and the more button when nothing is enabled", async () => {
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
    fireEvent.contextMenu(header.closest("tr") ?? header);
    expect(await screen.findByRole("menu", { name: "Grid actions" })).toBeVisible();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("menu", { name: "Grid actions" })).toBeNull();
    screen.getByRole("button", { name: "Grid actions" }).focus();
    await user.keyboard("{Enter}");
    expect(await screen.findByRole("menu", { name: "Grid actions" })).toBeVisible();
    await user.keyboard("{ArrowDown}");
    expect(screen.getByRole("menuitem", { name: "Show filters" })).toHaveFocus();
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
    expect(screen.getByRole("button", { name: "Grid actions" })).toBeVisible();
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
    expect(screen.getByRole("button", { name: "Grid actions" })).toHaveFocus();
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

  it("hides filters by default and clears them when hidden again", async () => {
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
});
