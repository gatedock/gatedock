import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { ManageGrantsDialog } from "./ManageGrantsDialog";

describe("ManageGrantsDialog scopes mode", () => {
  it("offers only permissions covered by live grants, honoring wildcards", async () => {
    const user = userEvent.setup();
    const anchor = document.createElement("div");
    document.body.appendChild(anchor);
    render(
      <ManageGrantsDialog
        mode="scopes"
        scopesOpen
        scopeSubject="laptop"
        scopes={[]}
        scopeOptions={["/Routes/calc-api/api/add", "/Routes/calc-api/*", "/Routes/iam/*"]}
        effectiveGrants={["/Routes/calc-api/*"]}
        anchor={anchor}
        onClose={vi.fn()}
        onScopesChange={vi.fn()}
      />,
    );

    await user.click(screen.getByRole("combobox", { name: "Add New" }));
    expect(await screen.findByRole("option", { name: "/Routes/calc-api/api/add" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "/Routes/calc-api/*" })).toBeInTheDocument();
    expect(screen.queryByRole("option", { name: "/Routes/iam/*" })).not.toBeInTheDocument();
  });

  it("highlights an uncovered scope and keeps it out of the Add dropdown", async () => {
    const user = userEvent.setup();
    const anchor = document.createElement("div");
    document.body.appendChild(anchor);
    render(
      <ManageGrantsDialog
        mode="scopes"
        scopesOpen
        scopeSubject="laptop"
        scopes={["/Routes/iam/*"]}
        uncoveredScopes={["/Routes/iam/*"]}
        scopeOptions={["/Routes/calc-api/*", "/Routes/iam/*"]}
        effectiveGrants={["/Routes/calc-api/*"]}
        anchor={anchor}
        onClose={vi.fn()}
        onScopesChange={vi.fn()}
      />,
    );

    const row = screen.getByText("/Routes/iam/*").closest("tr");
    expect(row).toHaveClass("gd-scope-uncovered");
    expect(screen.getByText("You no longer have this permission, so this scope has no effect.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Remove scope /Routes/iam/*" })).toBeInTheDocument();

    await user.click(screen.getByRole("combobox", { name: "Add New" }));
    expect(await screen.findByRole("option", { name: "/Routes/calc-api/*" })).toBeInTheDocument();
    expect(screen.queryByRole("option", { name: "/Routes/iam/*" })).not.toBeInTheDocument();
  });

  it("does not claim the user has no permissions when every covered scope is already selected", () => {
    const anchor = document.createElement("div");
    document.body.appendChild(anchor);
    render(
      <ManageGrantsDialog
        mode="scopes"
        scopesOpen
        scopeSubject="laptop"
        scopes={["/IAM/Tokens/CreateSelf", "/IAM/Tokens/ReadSelf"]}
        uncoveredScopes={["/IAM/Tokens/ReadSelf"]}
        scopeOptions={["/IAM/Tokens/CreateSelf"]}
        effectiveGrants={["/IAM/Tokens/CreateSelf"]}
        anchor={anchor}
        onClose={vi.fn()}
        onScopesChange={vi.fn()}
      />,
    );

    expect(screen.getByText("No more permissions to add.")).toBeInTheDocument();
    expect(screen.queryByText("You have no effective permissions to scope.")).not.toBeInTheDocument();
  });
});
