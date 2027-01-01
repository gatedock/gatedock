import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { TokenShownOnce } from "./TokenShownOnce";

describe("TokenShownOnce", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.useRealTimers();
  });

  it("shows the token in a read-only field and the copy-now warning", () => {
    render(<TokenShownOnce token="gd_live_example" />);
    const field = screen.getByRole("textbox", { name: "Token" });
    expect(field).toHaveValue("gd_live_example");
    expect(field).toHaveAttribute("readonly");
    expect(field).toHaveClass("gd-token-once-value");
    expect(screen.getByText("Copy this token now. You won't be able to see it again.")).toBeInTheDocument();
    const button = screen.getByRole("button", { name: "Copy token" });
    expect(button).toHaveAttribute("title", "Copy token");
  });

  it("copies the token and briefly shows Copied", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    const user = userEvent.setup();
    Object.defineProperty(navigator, "clipboard", {
      configurable: true,
      value: { writeText },
    });
    render(<TokenShownOnce token="gd_live_example" />);

    await user.click(screen.getByRole("button", { name: "Copy token" }));

    expect(writeText).toHaveBeenCalledWith("gd_live_example");
    expect(screen.getByText("Copied")).toBeInTheDocument();
  });
});
