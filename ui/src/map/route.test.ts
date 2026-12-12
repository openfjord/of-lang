// @vitest-environment node
import { describe, expect, it } from "vitest";

import { box, mapOf } from "./fixture.test-helpers";
import { layoutMap, type Layout, type Rect } from "./layout";
import { clashesOf, cornersOf, headHitsOf, underOf } from "./paths.test-helpers";
import { HEAD, routeArrows, type Arrow } from "./route";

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

// A layout of the given boxes alone, each as its x, y, width and height.
function layoutOf(boxes: Record<string, readonly [number, number, number, number]>): Layout {
  const rects = new Map(
    Object.entries(boxes).map(([name, [x, y, width, height]]) => [name, { x, y, width, height }]),
  );
  return { width: 0, height: 0, packages: new Map(), bands: new Map(), boxes: rects };
}

function arrowsOf(links: readonly (readonly [string, string])[]): Arrow[] {
  return links.map(([from, to], i) => ({
    name: `${from} → ${to} ${i}`,
    from,
    to,
    derived: false,
    style: { emphasis: "normal", collapsed: false },
  }));
}

// The arrows must stay readable: none crosses another, none runs on top of another, none runs
// under a box, and no line passes through an arrowhead.
function expectClear(routed: ReturnType<typeof routeArrows>, layout: Layout) {
  const { crossings, hidden } = clashesOf(routed);
  expect(crossings).toEqual([]);
  expect(hidden).toEqual([]);
  expect(underOf(routed, layout.boxes)).toEqual([]);
  expect(headHitsOf(routed, HEAD)).toEqual([]);
}

describe("routeArrows on a busy map", () => {
  it("passes no line through an arrowhead, many arrows into one side", () => {
    const layout = layoutOf({
      C: [400, 300, 240, 330],
      A: [0, 0, 240, 57],
      B: [0, 300, 240, 57],
      D: [0, 600, 240, 57],
      E: [0, 900, 240, 57],
    });
    const arrows = arrowsOf(
      ["A", "B", "D", "E"].flatMap((b) => [
        [b, "C"] as const,
        [b, "C"] as const,
        ["C", b] as const,
      ]),
    );
    const routed = routeArrows(arrows, layout);
    expect(routed).toHaveLength(arrows.length);
    expect(headHitsOf(routed, HEAD)).toEqual([]);
    expect(underOf(routed, layout.boxes)).toEqual([]);
  });

  it("loops a self-link off another side when a box sits close to its right", () => {
    const layout = layoutOf({ A: [0, 0, 240, 200], B: [258, 0, 170, 140] });
    const arrows = arrowsOf([
      ["A", "A"],
      ["A", "A"],
      ["A", "B"],
    ]);
    const routed = routeArrows(arrows, layout);
    expect(underOf(routed, layout.boxes)).toEqual([]);
    expect(headHitsOf(routed, HEAD)).toEqual([]);
  });

  it("joins two boxes from the middle of one side to the middle of the other", () => {
    const layout = layoutOf({ A: [0, 0, 240, 57], B: [400, 100, 240, 57] });
    const [r] = routeArrows(arrowsOf([["A", "B"]]), layout);
    const pts = cornersOf(r?.d ?? "");
    expect(pts[0]).toEqual([241, 28.5]);
    expect([r?.head.x, r?.head.y]).toEqual([399, 128.5]);
  });

  it("draws a star around one box with no crossing and nothing hidden", () => {
    const layout = layoutOf({
      C: [400, 400, 240, 57],
      N: [400, 200, 240, 57],
      S: [400, 600, 240, 57],
      E: [800, 400, 240, 57],
      W: [0, 400, 240, 57],
      NE: [800, 200, 240, 57],
      NW: [0, 200, 240, 57],
      SE: [800, 600, 240, 57],
      SW: [0, 600, 240, 57],
    });
    const around = ["N", "S", "E", "W", "NE", "NW", "SE", "SW"];
    const arrows = arrowsOf([
      ...around.flatMap((b) => [[b, "C"] as const, ["C", b] as const]),
      ["E", "C"],
    ]);
    const routed = routeArrows(arrows, layout);
    expect(routed).toHaveLength(arrows.length);
    expectClear(routed, layout);
  });

  it("draws the arrows between closed packages with no crossing and nothing hidden", () => {
    const layout = layoutOf({
      core: [680, 945, 560, 510],
      ai: [0, 895, 560, 510],
      bots: [680, 0, 560, 510],
      business: [1360, 0, 560, 510],
      dating: [2203, 750, 560, 510],
      out: [2226, 1354, 560, 510],
      pay: [1020, 1890, 560, 510],
      phone: [340, 1890, 560, 510],
      plus: [1780, 1904, 560, 510],
      stickers: [0, 45, 560, 510],
    });
    const links = [
      ["ai", "core", 3],
      ["core", "ai", 1],
      ["bots", "core", 3],
      ["core", "bots", 1],
      ["business", "core", 4],
      ["core", "business", 2],
      ["dating", "core", 2],
      ["out", "core", 2],
      ["pay", "core", 5],
      ["phone", "core", 1],
      ["plus", "core", 3],
      ["stickers", "core", 2],
      ["stickers", "bots", 1],
      ["core", "stickers", 1],
    ] as const;
    const arrows = arrowsOf(links.map(([from, to]) => [from, to]));
    const routed = routeArrows(arrows, layout, {
      lead: 24,
      labels: new Map(arrows.map((a, i) => [a.name, String(links[i]?.[2])])),
      label: { font: 22, pad: 12, height: 34 },
    });
    expect(routed).toHaveLength(arrows.length);
    expectClear(routed, layout);
  });
});
