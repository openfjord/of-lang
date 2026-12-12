// @vitest-environment node
import { describe, expect, it } from "vitest";

import { box, mapOf } from "./fixture.test-helpers";
import { layoutMap, type Rect } from "./layout";
import { routeArrows } from "./route";

const map = mapOf(
  [
    box("Service", "service", { rows: 3 }),
    box("PublicService", "service", { extends: "Service", rows: 1 }),
    box("Table", "table"),
    box("Column", "table", { rows: 6 }),
    box("DataClass", "data"),
    box("Backup", "backup"),
  ],
  [
    ["holdsData", "Table", "DataClass"],
    ["runs", "Service", "Table"],
    ["serves", "PublicService", "Table"],
    ["backs", "Backup", "Table"],
    ["has", "Table", "Column"],
    ["parent", "Service", "Service"],
    ["broken", "Service", "Nowhere"],
  ],
);

// A point lies on the border of a box when it is on one of its sides, within the 1 unit that the
// router leaves outside it.
function onBorder(x: number, y: number, r: Rect): boolean {
  const e = 1.5;
  const withinX = x >= r.x - e && x <= r.x + r.width + e;
  const withinY = y >= r.y - e && y <= r.y + r.height + e;
  const onX = Math.abs(x - r.x) <= e || Math.abs(x - (r.x + r.width)) <= e;
  const onY = Math.abs(y - r.y) <= e || Math.abs(y - (r.y + r.height)) <= e;
  return (onX && withinY) || (onY && withinX);
}

describe("routeArrows", () => {
  const layout = layoutMap(map);
  const routed = routeArrows(map.arrows, layout);

  it("skips an arrow whose end box is missing", () => {
    expect(routed.map((r) => r.name)).not.toContain("broken");
    expect(routed).toHaveLength(map.arrows.length - 1);
  });

  it("starts and ends each arrow on its boxes' borders", () => {
    for (const r of routed) {
      const from = layout.boxes.get(r.from);
      const to = layout.boxes.get(r.to);
      if (!from || !to) throw new Error("missing box");
      const m = /^M([-\d.]+),([-\d.]+) /.exec(r.d);
      expect(m).not.toBeNull();
      expect(onBorder(Number(m?.[1]), Number(m?.[2]), from)).toBe(true);
      expect(onBorder(r.head.x, r.head.y, to)).toBe(true);
      expect(r.d.endsWith(`L${r.head.x},${r.head.y}`)).toBe(true);
    }
  });

  it("runs each arrow along the axes, and rounds its corners", () => {
    const along = (a: number[], b: number[]) =>
      Math.abs((a[0] ?? 0) - (b[0] ?? 0)) < 0.02 || Math.abs((a[1] ?? 0) - (b[1] ?? 0)) < 0.02;
    let corners = 0;
    for (const r of routed) {
      const parts = r.d.match(/[MLQ][^MLQ]*/g) ?? [];
      let at: number[] = [];
      for (const part of parts) {
        const pts = part
          .slice(1)
          .trim()
          .split(" ")
          .map((xy) => xy.split(",").map(Number));
        if (part[0] === "Q") corners++;
        for (const pt of part[0] === "M" ? [] : pts) {
          expect(along(at, pt)).toBe(true);
          at = pt;
        }
        if (part[0] === "M") at = pts[0] ?? [];
      }
    }
    expect(corners).toBeGreaterThan(0);
  });

  it("loops a self-link off one side", () => {
    const self = routed.find((r) => r.name === "parent");
    const b = layout.boxes.get("Service");
    if (!self || !b) throw new Error("missing");
    expect(self.head.x).toBeCloseTo(b.x + b.width + 1, 1);
    // The head comes back into the side it left: it points left.
    expect(Math.abs(self.head.angle)).toBeGreaterThan(90);
  });

  it("places labels clear of each other where it can", () => {
    const labels = routed.map((r) => `${r.label.x},${r.label.y}`);
    expect(new Set(labels).size).toBe(labels.length);
  });

  it("gives the same routes for the same input", () => {
    expect(routeArrows(structuredClone(map.arrows), layoutMap(structuredClone(map)))).toEqual(
      routed,
    );
  });
});
