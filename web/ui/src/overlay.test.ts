import { describe, expect, it } from "vitest";
import { fixedContainingBlock, fixedPositionForViewportPoint } from "./overlay";

function rect(left: number, top: number, width: number, height: number): DOMRect {
  return {
    x: left,
    y: top,
    left,
    top,
    width,
    height,
    right: left + width,
    bottom: top + height,
    toJSON() {
      return {};
    },
  };
}

describe("fixedPositionForViewportPoint", () => {
  it("keeps viewport coordinates when no ancestor creates a containing block", () => {
    const node = document.createElement("div");
    document.body.appendChild(node);
    expect(fixedContainingBlock(node)).toBeNull();
    expect(fixedPositionForViewportPoint(node, 40, 80)).toEqual({ left: 40, top: 80 });
    node.remove();
  });

  it("subtracts a transformed ancestor so the menu stays at the click point", () => {
    const block = document.createElement("div");
    block.style.transform = "translate(-50%, -50%)";
    block.style.borderLeftWidth = "2px";
    block.style.borderTopWidth = "2px";
    block.style.borderLeftStyle = "solid";
    block.style.borderTopStyle = "solid";
    const child = document.createElement("div");
    block.appendChild(child);
    document.body.appendChild(block);
    block.getBoundingClientRect = () => rect(120, 60, 400, 300);

    expect(fixedContainingBlock(child)).toBe(block);
    expect(fixedPositionForViewportPoint(child, 200, 140)).toEqual({ left: 78, top: 78 });
    block.remove();
  });
});
