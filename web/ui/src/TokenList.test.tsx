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
    expect(screen.getByRole("button", { name: "Revoke" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Delete ci" })).not.toBeInTheDocument();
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

    await user.click(screen.getByRole("button", { name: "Delete ci" }));
    expect(confirm).toHaveBeenCalledWith("Delete this token? It cannot be recovered.");
    expect(onDelete).not.toHaveBeenCalled();

    confirm.mockReturnValue(true);
    await user.click(screen.getByRole("button", { name: "Delete ci" }));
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
});
