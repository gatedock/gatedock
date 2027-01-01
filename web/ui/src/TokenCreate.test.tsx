import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { TokenCreate } from "./TokenCreate";

describe("TokenCreate", () => {
  it("shows the scopes selector for a user PAT and the shown-once panel after create", async () => {
    const user = userEvent.setup();
    const onCreate = vi.fn().mockResolvedValue("gd_pat_example");
    render(<TokenCreate kind="user" scopeChoices={["/IAM/Tokens/CreateSelf"]} onCreate={onCreate} />);

    await user.click(screen.getByRole("button", { name: "Create token" }));
    expect(screen.getByText("Scopes")).toBeInTheDocument();
    expect(screen.queryByText("This token always has the same permissions as this service account.")).not.toBeInTheDocument();
    await user.click(screen.getByRole("checkbox"));
    await user.type(screen.getByLabelText("Name"), "laptop");
    await user.click(screen.getByRole("button", { name: "Create token" }));

    expect(onCreate).toHaveBeenCalledWith({
      name: "laptop",
      description: "",
      expires_in_days: 30,
      scopes: ["/IAM/Tokens/CreateSelf"],
    });
    expect(screen.getByText("Token (shown once)")).toBeInTheDocument();
    expect(screen.getByRole("textbox", { name: "Token" })).toHaveValue("gd_pat_example");
  });

  it("shows the inherit line for a service account and hides scopes", async () => {
    const user = userEvent.setup();
    render(<TokenCreate kind="service_account" onCreate={async () => "gd_sa_example"} />);

    await user.click(screen.getByRole("button", { name: "Create token" }));
    expect(screen.getByText("This token always has the same permissions as this service account.")).toBeInTheDocument();
    expect(screen.queryByText("Scopes")).not.toBeInTheDocument();
  });
});
