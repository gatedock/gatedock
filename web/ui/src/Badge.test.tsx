import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Badge, httpMethodTone, httpStatusTone } from "./Badge";

describe("Badge", () => {
  it("renders each tone as a compact pill", () => {
    render(<Badge tone="success">allow</Badge>);
    const badge = screen.getByText("allow");
    expect(badge).toHaveClass("gd-badge", "gd-badge-success");
  });

  it("maps HTTP status classes and methods to tones", () => {
    expect(httpStatusTone(204)).toBe("success");
    expect(httpStatusTone(302)).toBe("info");
    expect(httpStatusTone(404)).toBe("warning");
    expect(httpStatusTone(503)).toBe("danger");
    expect(httpMethodTone("GET")).toBe("success");
    expect(httpMethodTone("POST")).toBe("info");
    expect(httpMethodTone("DELETE")).toBe("danger");
  });
});
