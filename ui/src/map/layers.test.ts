// @vitest-environment node
import { describe, expect, it } from "vitest";

import { fitName, isReadable, PLACE, READABLE } from "./layers";

describe("isReadable", () => {
  it("says text can be read while it is at least the readable height on the screen", () => {
    expect(isReadable(10, READABLE / 10)).toBe(true);
    expect(isReadable(10, READABLE / 10 - 0.01)).toBe(false);
  });
});

describe("fitName", () => {
  it("draws a name at a fixed size on the screen, whatever the zoom", () => {
    const room = { width: 4000, height: 4000 };
    for (const k of [0.1, 0.3, 1])
      expect((fitName("Account", room, PLACE.box, k) ?? 0) * k).toBe(PLACE.box);
  });

  it("leaves out a name that does not fit its place", () => {
    const box = { width: 240, height: 57 };
    expect(fitName("Account", box, PLACE.box, 0.5)).toBeDefined();
    expect(fitName("Account", box, PLACE.box, 0.1)).toBeUndefined();
    expect(fitName("A".repeat(80), box, PLACE.box, 1)).toBeUndefined();
  });
});
