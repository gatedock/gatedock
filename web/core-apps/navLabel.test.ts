import assert from "node:assert/strict";
import { test } from "node:test";
import { JSDOM } from "jsdom";
import {
  applyNavLabelOverride,
  navLabelPlain,
  sanitizeNavLabelHTML,
} from "./src/navLabel.ts";

const dom = new JSDOM("<!doctype html><html><body></body></html>");
Object.assign(globalThis, {
  window: dom.window,
  document: dom.window.document,
  Node: dom.window.Node,
  HTMLElement: dom.window.HTMLElement,
});

test("applyNavLabelOverride substitutes prefix, suffix, both, and replace", () => {
  assert.deepEqual(applyNavLabelOverride("", "Phones"), { html: "Phones", text: "Phones" });
  assert.equal(applyNavLabelOverride("RC East — {label}", "Phones").text, "RC East — Phones");
  assert.equal(applyNavLabelOverride("{label} (dev)", "Phones").text, "Phones (dev)");
  assert.equal(applyNavLabelOverride("East {label} west", "Phones").text, "East Phones west");
  assert.equal(applyNavLabelOverride("Directory", "Phones").text, "Directory");
});

test("applyNavLabelOverride keeps the example superscript style", () => {
  const got = applyNavLabelOverride('{label}<sup style="color: red;">dev</sup>', "Phones");
  assert.match(got.html, /Phones/);
  assert.match(got.html, /<sup/i);
  assert.match(got.html, /dev/);
  assert.match(got.html.toLowerCase(), /color:\s*red/);
  assert.equal(navLabelPlain(got.html), "Phonesdev");
});

test("sanitizeNavLabelHTML strips XSS attempts", () => {
  const attempts = [
    '<script>alert(1)</script>{label}',
    '{label}<img src=x onerror=alert(1)>',
    '{label}<sup onclick="alert(1)">dev</sup>',
    '<a href="javascript:alert(1)">{label}</a>',
    '{label}<sup style="background: url(javascript:alert(1))">dev</sup>',
    '{label}<span style="color: expression(alert(1))">x</span>',
    '{label}<span style="background-color: url(https://evil.example)">x</span>',
  ];
  for (const input of attempts) {
    const got = sanitizeNavLabelHTML(input).toLowerCase();
    for (const bad of ["<script", "onerror", "onclick", "javascript:", "<img", "<a ", "url(", "expression"]) {
      assert.equal(got.includes(bad), false, `${input} still contains ${bad}: ${got}`);
    }
  }
});
