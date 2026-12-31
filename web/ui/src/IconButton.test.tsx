import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { IconButton } from "./IconButton";

describe("IconButton", () => {
  it("uses the label as the accessible name and tooltip", () => {
    render(
      <IconButton label="Refresh metadata">
        <svg aria-hidden="true" />
      </IconButton>,
    );
    const button = screen.getByRole("button", { name: "Refresh metadata" });
    expect(button).toHaveAttribute("title", "Refresh metadata");
    expect(button).toHaveClass("gd-btn", "gd-icon-btn");
    expect(button).toHaveTextContent("");
  });

  it("keeps the accessible name when a custom tooltip is set", () => {
    render(
      <IconButton label="Refresh metadata" title="Enable this Docked App to refresh" disabled>
        <svg aria-hidden="true" />
      </IconButton>,
    );
    const button = screen.getByRole("button", { name: "Refresh metadata" });
    expect(button).toBeDisabled();
    expect(button).toHaveAttribute("title", "Enable this Docked App to refresh");
  });
});
