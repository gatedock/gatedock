import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { TokenListCard } from "./TokenListCard";

describe("TokenListCard", () => {
  it("shows name, truncated description, prefix, status, and meta line", () => {
    render(
      <ul>
        <TokenListCard
          name="ci-token"
          description="deploy pipeline token"
          prefix="gd_abcd"
          createdAt={new Date().toISOString()}
          expiresAt={null}
          actions={<button type="button">Revoke</button>}
        />
      </ul>,
    );
    expect(screen.getByText("ci-token")).toHaveClass("gd-token-card-name");
    expect(screen.getByText("deploy pipeline token")).toHaveAttribute("title", "deploy pipeline token");
    expect(screen.getByText("gd_abcd")).toHaveClass("gd-token-card-prefix");
    expect(screen.getByText("Active")).toBeInTheDocument();
    expect(screen.getByText(/Created just now · Never expires/)).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Revoke" })).toBeInTheDocument();
  });
});
