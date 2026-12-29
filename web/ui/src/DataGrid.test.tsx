import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DataGrid } from "./DataGrid";
import type { DataGridColumn } from "./types";

type Row = { id: string; name: string; email: string };

const columns: DataGridColumn<Row>[] = [
  { id: "name", header: "Name", cell: (r) => r.name, accessor: (r) => r.name },
  { id: "email", header: "Email", cell: (r) => r.email, accessor: (r) => r.email },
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
    await user.click(screen.getByRole("checkbox", { name: /Email/ }));
    expect(screen.queryByRole("columnheader", { name: /Email/ })).toBeNull();
    await waitFor(() => {
      const cached = JSON.parse(localStorage.getItem("gatedock.grid.iam.users") || "{}");
      expect(cached.columnVisibility?.email).toBe(false);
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
          pinning: false,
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
    expect(screen.getByRole("menuitem", { name: "Reset columns" })).toHaveFocus();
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
    await user.type(screen.getByLabelText("Filter Name"), "nobody");
    expect(screen.getByText("No matching rows")).toBeVisible();
    expect(screen.queryByRole("button", { name: "Clear filters" })).toBeNull();
    expect(screen.getByRole("columnheader", { name: /Name/ })).toBeVisible();
    expect(screen.getByLabelText("Filter Name")).toBeVisible();
    expect(screen.getByRole("button", { name: "Grid actions" })).toBeVisible();
    await openActions(user);
    await user.click(screen.getByRole("menuitem", { name: "Columns" }));
    expect(screen.getByRole("group", { name: "Column visibility" })).toBeVisible();
    await user.keyboard("{Escape}");
    await user.clear(screen.getByLabelText("Filter Name"));
    expect(screen.queryByText("No matching rows")).toBeNull();
    expect(screen.getByRole("cell", { name: "admin" })).toBeVisible();
    expect(screen.getByLabelText("Filter Name")).toHaveValue("");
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
});
