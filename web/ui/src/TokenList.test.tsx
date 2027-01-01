import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { TokenList } from "./TokenList";

const active = {
  id: "tok_1",
  name: "ci",
  prefix: "gd_abcd",
  created_at: "2027-01-01T00:00:00Z",
  expires_at: null,
};

describe("TokenList", () => {
  it("renders shared token cards with Revoke while the token is active", () => {
    render(<TokenList tokens={[active]} onRevoke={vi.fn()} onDelete={vi.fn()} />);

    expect(screen.getByText("ci")).toHaveClass("gd-token-card-name");
    expect(screen.getByRole("button", { name: "Revoke token" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Delete token" })).toHaveAttribute("title", "Delete token");
  });

  it("asks for confirmation before revoking", async () => {
    const user = userEvent.setup();
    const onRevoke = vi.fn();
    render(<TokenList tokens={[active]} onRevoke={onRevoke} onDelete={vi.fn()} />);

    await user.click(screen.getByRole("button", { name: "Revoke token" }));
    const dialog = await screen.findByRole("dialog", { name: "Revoke token?" });
    expect(dialog).toHaveTextContent("ci stops working immediately. This can't be undone.");
    await user.click(dialog.querySelector(".gd-grid-dialog-action-buttons button:last-child") as HTMLElement);
    expect(onRevoke).toHaveBeenCalledWith("tok_1");
  });

  it("does not revoke when the confirmation is cancelled", async () => {
    const user = userEvent.setup();
    const onRevoke = vi.fn();
    render(<TokenList tokens={[active]} onRevoke={onRevoke} onDelete={vi.fn()} />);

    await user.click(screen.getByRole("button", { name: "Revoke token" }));
    const dialog = await screen.findByRole("dialog", { name: "Revoke token?" });
    await user.click(dialog.querySelector(".gd-grid-dialog-action-buttons button") as HTMLElement);
    expect(onRevoke).not.toHaveBeenCalled();
  });

  it("asks the same delete confirmation before calling onDelete", async () => {
    const user = userEvent.setup();
    const onDelete = vi.fn();
    const confirm = vi.spyOn(window, "confirm").mockReturnValue(false);
    render(
      <TokenList
        tokens={[{ ...active, revoked_at: "2027-01-01T01:00:00Z" }]}
        onRevoke={vi.fn()}
        onDelete={onDelete}
      />,
    );

    expect(screen.queryByRole("button", { name: "Revoke token" })).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Delete token" }));
    expect(confirm).toHaveBeenCalledWith("Delete this token? It cannot be recovered.");
    expect(onDelete).not.toHaveBeenCalled();

    confirm.mockReturnValue(true);
    await user.click(screen.getByRole("button", { name: "Delete token" }));
    expect(onDelete).toHaveBeenCalledWith("tok_1");
    confirm.mockRestore();
  });

  it("shows PAT scopes only when asked and only for user tokens", () => {
    const { rerender } = render(
      <TokenList
        tokens={[{ ...active, owner_type: "user", scopes: ["/IAM/Tokens/CreateSelf"] }]}
        showScopes
        onRevoke={vi.fn()}
        onDelete={vi.fn()}
      />,
    );
    expect(screen.getByText("/IAM/Tokens/CreateSelf")).toHaveClass("gd-token-card-scope");

    rerender(
      <TokenList
        tokens={[{ ...active, owner_type: "service_account", scopes: ["/IAM/Tokens/CreateSelf"] }]}
        showScopes
        onRevoke={vi.fn()}
        onDelete={vi.fn()}
      />,
    );
    expect(screen.queryByText("/IAM/Tokens/CreateSelf")).not.toBeInTheDocument();
  });

  it("deletes an active token after the same confirmation", async () => {
    const user = userEvent.setup();
    const onDelete = vi.fn();
    const confirm = vi.spyOn(window, "confirm").mockReturnValue(true);
    render(<TokenList tokens={[active]} onRevoke={vi.fn()} onDelete={onDelete} />);
    await user.click(screen.getByRole("button", { name: "Delete token" }));
    expect(confirm).toHaveBeenCalledWith("Delete this token? It cannot be recovered.");
    expect(onDelete).toHaveBeenCalledWith("tok_1");
    confirm.mockRestore();
  });

  it("shows Edit scopes only for an active user PAT when asked", async () => {
    const user = userEvent.setup();
    const onEditScopes = vi.fn();
    render(
      <TokenList
        tokens={[{ ...active, owner_type: "user", scopes: ["/IAM/Tokens/CreateSelf"] }]}
        showScopes
        onRevoke={vi.fn()}
        onDelete={vi.fn()}
        onEditScopes={onEditScopes}
      />,
    );
    await user.click(screen.getByRole("button", { name: "Edit scopes" }));
    expect(onEditScopes).toHaveBeenCalled();
  });

  it("puts a Create token icon button on the heading row", async () => {
    const user = userEvent.setup();
    const onCreate = vi.fn();
    render(
      <TokenList
        tokens={[]}
        heading="Tokens"
        canCreate
        onCreate={onCreate}
        empty={<p>None</p>}
        onRevoke={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    const button = screen.getByRole("button", { name: "Create token" });
    expect(button).toHaveAttribute("title", "Create token");
    expect(button).toHaveClass("gd-icon-btn");
    expect(screen.getByRole("heading", { name: "Tokens" })).toBeInTheDocument();
    await user.click(button);
    expect(onCreate).toHaveBeenCalled();
  });

  it("hides the create button when create is not allowed", () => {
    render(
      <TokenList
        tokens={[active]}
        heading="Tokens"
        onRevoke={vi.fn()}
        onDelete={vi.fn()}
      />,
    );
    expect(screen.queryByRole("button", { name: "Create token" })).not.toBeInTheDocument();
  });
});
