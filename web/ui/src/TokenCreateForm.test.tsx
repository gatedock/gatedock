import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { TokenCreateForm } from "./TokenCreateForm";

describe("TokenCreateForm", () => {
  it("defaults to 30 days and offers Never and Custom", async () => {
    const user = userEvent.setup();
    const onCreate = vi.fn();
    render(<TokenCreateForm busy={false} onCancel={() => undefined} onCreate={onCreate} />);

    const expiry = screen.getByLabelText("Expires in");
    expect(expiry).toHaveValue("30");
    expect(screen.getByRole("option", { name: "1 day" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "7 days" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "365 days" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Never" })).toBeInTheDocument();
    expect(screen.getByRole("option", { name: "Custom…" })).toBeInTheDocument();

    await user.selectOptions(expiry, "never");
    expect(screen.getByText("This token never expires. Revoke it when it's no longer needed.")).toBeInTheDocument();
    await user.selectOptions(expiry, "custom");
    expect(screen.getByLabelText("Custom expiry days")).toHaveValue(30);
  });

  it("submits a never-expiring token", async () => {
    const user = userEvent.setup();
    const onCreate = vi.fn();
    render(<TokenCreateForm busy={false} onCancel={() => undefined} onCreate={onCreate} />);

    const name = screen.getByLabelText("Name");
    const description = screen.getByLabelText("Description");
    expect(name.closest(".gd-token-form-identity")).toBe(description.closest(".gd-token-form-identity"));
    expect(screen.getByText("Name")).toHaveClass("gd-token-field-label");
    expect(screen.getByText("Description")).toHaveClass("gd-token-field-label");

    await user.type(name, "ci");
    await user.selectOptions(screen.getByLabelText("Expires in"), "never");
    await user.click(screen.getByRole("button", { name: "Create token" }));

    expect(onCreate).toHaveBeenCalledWith({ name: "ci", description: "", expires_in_days: null });
  });
});
