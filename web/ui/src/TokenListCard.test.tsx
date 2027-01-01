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
    expect(screen.getByText(/Created just now/)).toBeInTheDocument();
    expect(screen.getByText("Never expires")).toBeInTheDocument();
    expect(screen.getByText("Never used")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Revoke" })).toBeInTheDocument();
    expect(screen.queryByText("User")).not.toBeInTheDocument();
  });

  it("shows the principal type and name when asked", () => {
    render(
      <ul>
        <TokenListCard
          name="ci-token"
          prefix="gd_abcd"
          createdAt={new Date().toISOString()}
          showPrincipal
          principalType="Service Account"
          principalName="deploy-bot"
        />
      </ul>,
    );
    expect(screen.getByText("Service Account")).toHaveClass("gd-token-card-principal-type");
    expect(screen.getByText("deploy-bot")).toHaveClass("gd-token-card-principal-name");
  });

  it("shows selected scopes as wrapping chips when asked", () => {
    render(
      <ul>
        <TokenListCard
          name="laptop"
          prefix="gd_abcd"
          createdAt={new Date().toISOString()}
          scopes={["/IAM/Tokens/CreateSelf", "/Routes/calc-api/*"]}
        />
      </ul>,
    );
    expect(screen.getByText("/IAM/Tokens/CreateSelf")).toHaveClass("gd-token-card-scope");
    expect(screen.getByText("/Routes/calc-api/*")).toHaveClass("gd-token-card-scope");
  });

  it("shows when scopes last changed", () => {
    render(
      <ul>
        <TokenListCard
          name="laptop"
          prefix="gd_abcd"
          createdAt={new Date().toISOString()}
          scopesUpdatedAt={new Date().toISOString()}
        />
      </ul>,
    );
    expect(screen.getByText(/Scopes changed just now/)).toBeInTheDocument();
  });

  it("marks an uncovered scope chip in red with the no-effect tooltip", () => {
    render(
      <ul>
        <TokenListCard
          name="laptop"
          prefix="gd_abcd"
          createdAt={new Date().toISOString()}
          scopes={[{ path: "/Routes/calc-api/api/add", covered: false }]}
        />
      </ul>,
    );
    const chip = screen.getByText("/Routes/calc-api/api/add");
    expect(chip).toHaveClass("gd-token-card-scope-uncovered");
    expect(chip).toHaveAttribute("title", "You no longer have this permission, so this scope has no effect.");
  });

  it("hides scopes when the card is not asked to show them", () => {
    render(
      <ul>
        <TokenListCard name="ci-token" prefix="gd_abcd" createdAt={new Date().toISOString()} />
      </ul>,
    );
    expect(screen.queryByText("/IAM/Tokens/CreateSelf")).not.toBeInTheDocument();
  });
});
