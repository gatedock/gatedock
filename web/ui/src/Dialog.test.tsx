import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useEffect, useRef, useState } from "react";
import { describe, expect, it } from "vitest";
import { Dialog } from "./Dialog";

function Harness() {
  const anchorRef = useRef<HTMLDivElement>(null);
  const buttonRef = useRef<HTMLButtonElement>(null);
  const [open, setOpen] = useState(false);
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  useEffect(() => {
    setAnchor(anchorRef.current);
  }, []);
  return (
    <div ref={anchorRef}>
      <button ref={buttonRef} type="button" onClick={() => setOpen(true)}>
        Open
      </button>
      <Dialog
        open={open}
        title="Example"
        anchor={anchor}
        returnFocus={buttonRef.current}
        onClose={() => setOpen(false)}
        footerError={
          <button type="button" className="gd-grid-dialog-footer-error" role="alert" aria-live="assertive">
            Couldn't save — see error above
          </button>
        }
        footer={
          <button type="button" onClick={() => setOpen(false)}>
            Cancel
          </button>
        }
      >
        <label>
          Name
          <input />
        </label>
      </Dialog>
    </div>
  );
}

describe("Dialog", () => {
  it("traps focus, closes on Escape, and returns focus to the opener", async () => {
    const user = userEvent.setup();
    render(<Harness />);
    await user.click(screen.getByRole("button", { name: "Open" }));
    const dialog = await screen.findByRole("dialog", { name: "Example" });
    expect(dialog).toHaveAttribute("aria-modal", "true");
    const close = screen.getByRole("button", { name: "Close" });
    expect(close).toHaveAttribute("title", "Close");
    expect(close).toHaveClass("gd-dialog-close");
    expect(close).toHaveTextContent("");
    expect(screen.getByRole("alert")).toHaveTextContent("Couldn't save — see error above");
    expect(screen.getByLabelText("Name")).toHaveFocus();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByRole("button", { name: "Open" })).toHaveFocus();
  });
});
