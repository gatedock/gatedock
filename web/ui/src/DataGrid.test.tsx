import { render, screen, waitFor } from "@testing-library/react";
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
    await user.click(screen.getByRole("button", { name: "Columns" }));
    await user.click(screen.getByRole("checkbox", { name: /Email/ }));
    expect(screen.queryByRole("columnheader", { name: /Email/ })).toBeNull();
    await waitFor(() => {
      const cached = JSON.parse(localStorage.getItem("gatedock.grid.iam.users") || "{}");
      expect(cached.columnVisibility?.email).toBe(false);
    });
  });

  it("does not show Export CSV unless exportCsv is set", async () => {
    const { rerender } = render(
      <DataGrid gridId="iam.users" columns={columns} rows={rows} rowKey={(r) => r.id} />,
    );
    expect(await screen.findByRole("columnheader", { name: /Name/ })).toBeVisible();
    expect(screen.queryByRole("button", { name: "Export CSV" })).toBeNull();
    rerender(
      <DataGrid
        gridId="iam.users"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
        exportCsv
      />,
    );
    expect(screen.getByRole("button", { name: "Export CSV" })).toBeVisible();
  });

  it("hides opted-out controls", async () => {
    render(
      <DataGrid
        gridId="iam.users"
        columns={columns}
        rows={rows}
        rowKey={(r) => r.id}
        features={{ columnChooser: false, filters: false, reorder: false }}
      />,
    );
    expect(await screen.findByRole("columnheader", { name: /Name/ })).toBeVisible();
    expect(screen.queryByRole("button", { name: "Columns" })).toBeNull();
    expect(screen.queryByLabelText("Filter Name")).toBeNull();
    expect(screen.queryByRole("button", { name: /Reorder Name/ })).toBeNull();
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
