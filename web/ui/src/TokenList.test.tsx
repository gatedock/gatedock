import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { TokenList } from "./TokenList";

describe("TokenList", () => {
  it("renders shared token cards", () => {
    render(
      <TokenList
        tokens={[
          {
            id: "tok_1",
            name: "ci",
            prefix: "gd_abcd",
            created_at: "2027-01-01T00:00:00Z",
            expires_at: null,
          },
        ]}
        onRevoke={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    expect(screen.getByText("ci")).toHaveClass("gd-token-card-name");
    expect(screen.getByRole("button", { name: "Revoke" })).toBeInTheDocument();
  });
});
