// @vitest-environment node
import { describe, expect, it } from "vitest";

import { box, inside, mapOf, overlap } from "./fixture.test-helpers";
import {
  BAND,
  BOX,
  bandOrigin,
  LANE,
  layoutMap,
  PACKAGE,
  type Rect,
  roomFor,
  sizeBox,
} from "./layout";

const sample = mapOf(
  [
    box("Service", "service", { rows: 3 }),
    box("PublicService", "service", { extends: "Service", rows: 1 }),
    box("SharedService", "service", { extends: "Service", rows: 5 }),
    box("Table", "table"),
    box("Column", "table", { rows: 6 }),
    box("DataClass", "data"),
    box("Region", "data", { rows: 0 }),
    box("Backup", "backup"),
    box("Team", "org", { pkg: "@acme/org" }),
  ],
  [
    ["holdsData", "Table", "DataClass"],
    ["ownedBy", "Service", "Team"],
    ["backs", "Backup", "Table"],
    ["runs", "Service", "Table"],
  ],
  [
    ["service", "@acme/platform"],
    ["table", "@acme/platform"],
    ["data", "@acme/platform"],
    ["backup", "@acme/platform"],
    ["org", "@acme/org"],
  ],
);

function checkNesting(map: typeof sample): void {
  const l = layoutMap(map);
  const rects = [...l.boxes.values()];
  rects.forEach((a, i) => rects.slice(i + 1).forEach((b) => expect(overlap(a, b)).toBe(false)));
  for (const b of map.boxes) {
    const r = l.boxes.get(b.name);
    const band = l.bands.get(b.band);
    expect(r && band && inside(r, band)).toBe(true);
    if (r && band) expect(r.y).toBeGreaterThanOrEqual(band.y + BAND.header);
  }
  for (const b of map.bands) {
    const r = l.bands.get(b.id);
    const pkg = l.packages.get(b.package);
    expect(r && pkg && inside(r, pkg)).toBe(true);
  }
  const bands = [...l.bands.values()];
  bands.forEach((a, i) => bands.slice(i + 1).forEach((b) => expect(overlap(a, b)).toBe(false)));
  for (const p of l.packages.values()) {
    expect(p.x + p.width).toBeLessThanOrEqual(l.width);
    expect(p.y + p.height).toBeLessThanOrEqual(l.height);
  }
}

describe("sizeBox", () => {
  it("fits the header and rows, never narrower than the least width", () => {
    const s = sizeBox(box("A", "x", { rows: 3 }));
    expect(s.height).toBe(BOX.header + 3 * BOX.row + BOX.rowsPad);
    expect(s.width).toBe(BOX.minWidth);
    const long = sizeBox(box("A".repeat(60), "x", { rows: 0 }));
    expect(long.height).toBe(BOX.header);
    expect(long.width).toBeGreaterThan(60 * BOX.nameFont * BOX.charWidth);
  });
});

describe("layoutMap", () => {
  it("keeps boxes apart, each inside its band and each band inside its package", () => {
    checkNesting(sample);
  });

  it("gives each package at least the size of its card, so it takes one place open or closed", () => {
    const l = layoutMap({
      ...sample,
      packages: [...sample.packages, { name: "@acme/empty", own: true, readme: "" }],
    });
    for (const r of l.packages.values()) {
      expect(r.width).toBeGreaterThanOrEqual(PACKAGE.cardWidth);
      expect(r.height).toBeGreaterThanOrEqual(PACKAGE.header + PACKAGE.cardHeight + PACKAGE.pad);
    }
  });

  it("puts the package on the left and a dependency beside it", () => {
    const l = layoutMap(sample);
    const own = l.packages.get("@acme/platform");
    const dep = l.packages.get("@acme/org");
    expect(own && dep && dep.x >= own.x + own.width).toBe(true);
  });

  it("puts a kind above the kinds that extend it", () => {
    const l = layoutMap(sample);
    const parent = l.boxes.get("Service");
    for (const child of ["PublicService", "SharedService"]) {
      const c = l.boxes.get(child);
      expect(parent && c && parent.y + parent.height <= c.y).toBe(true);
    }
  });

  it("honors a position anchor", () => {
    const map = mapOf([
      box("A", "b"),
      box("B", "b", { anchor: { x: 300, y: 120 } }),
      box("C", "b"),
    ]);
    const l = layoutMap(map);
    const band = l.bands.get("b");
    const b = l.boxes.get("B");
    expect(band && b).toBeTruthy();
    if (band && b) {
      const o = bandOrigin(band);
      expect([b.x - o.x, b.y - o.y]).toEqual([300, 120]);
    }
  });

  it("puts a next-to box on the right side, and a later one past the earlier", () => {
    const map = mapOf([
      box("Service", "b", { anchor: { x: 0, y: 0 } }),
      box("Table", "b", { anchor: { rightOf: "Service" } }),
      box("Public", "b", { anchor: { below: "Service", gap: 40 } }),
      box("Shared", "b", { anchor: { below: "Service" } }),
      box("Lone", "b", { anchor: { leftOf: "Missing" } }),
    ]);
    const l = layoutMap(map);
    const s = l.boxes.get("Service");
    const t = l.boxes.get("Table");
    const p = l.boxes.get("Public");
    const sh = l.boxes.get("Shared");
    if (!s || !t || !p || !sh) throw new Error("missing box");
    expect(t.x).toBe(s.x + s.width + BOX.gap);
    expect(t.y).toBe(s.y);
    expect(p.x).toBe(s.x);
    expect(p.y).toBe(s.y + s.height + 40);
    expect(sh.x).toBe(s.x);
    expect(sh.y).toBe(p.y + p.height + BOX.gap);
    expect(l.boxes.has("Lone")).toBe(true);
  });

  it("packs the other boxes around the anchored ones", () => {
    const map = mapOf([
      box("A", "b", { rows: 4 }),
      box("B", "b", { rows: 1 }),
      box("C", "b", { rows: 7 }),
      box("D", "b", { rows: 2 }),
      box("Pinned", "b", { anchor: { x: 0, y: 0 }, rows: 3 }),
      box("Next", "b", { anchor: { rightOf: "Pinned" } }),
      box("Far", "b", { anchor: { x: 100, y: 250 } }),
    ]);
    checkNesting(map);
  });

  it("survives a cycle of anchors and keeps a cluster next to a packed box", () => {
    const map = mapOf([
      box("A", "b", { anchor: { rightOf: "B" } }),
      box("B", "b", { anchor: { leftOf: "A" } }),
      box("C", "b", { anchor: { below: "D" } }),
      box("D", "b"),
      box("E", "b"),
    ]);
    checkNesting(map);
    const l = layoutMap(map);
    const c = l.boxes.get("C");
    const d = l.boxes.get("D");
    expect(c && d && c.x === d.x && c.y === d.y + d.height + BOX.gap).toBe(true);
  });

  it("gives the same layout for the same input", () => {
    const a = layoutMap(sample);
    const b = layoutMap(structuredClone(sample));
    expect([...b.boxes]).toEqual([...a.boxes]);
    expect([...b.bands]).toEqual([...a.bands]);
    expect([...b.packages]).toEqual([...a.packages]);
  });

  it("puts the hub in the middle and the other packages around it, apart", () => {
    const names = ["@viber/core", ...Array.from({ length: 9 }, (_, i) => `@viber/p${i}`)];
    const map = {
      ...mapOf([]),
      packages: names.map((name) => ({ name, own: true, readme: "" })),
    };
    const l = layoutMap(map, "@viber/core");
    const rects = [...l.packages.values()];
    rects.forEach((a, i) => rects.slice(i + 1).forEach((b) => expect(overlap(a, b)).toBe(false)));
    const hub = l.packages.get("@viber/core");
    expect(hub).toBeDefined();
    if (hub === undefined) return;
    const middle = (r: Rect) => ({ x: r.x + r.width / 2, y: r.y + r.height / 2 });
    const others = rects.filter((r) => r !== hub);
    const left = others.filter((r) => middle(r).x < middle(hub).x).length;
    const above = others.filter((r) => middle(r).y < middle(hub).y).length;
    expect(Math.abs(left - (others.length - left))).toBeLessThanOrEqual(2);
    expect(Math.abs(above - (others.length - above))).toBeLessThanOrEqual(3);
  });

  it("moves a package off another that is pinned where it reaches", () => {
    const map = {
      ...mapOf(
        [box("A", "a", { rows: 12 }), box("B", "b", { pkg: "@acme/org", rows: 12 })],
        [],
        [
          ["a", "@acme/platform"],
          ["b", "@acme/org"],
        ],
      ),
    };
    const pinned = {
      ...map,
      packages: map.packages.map((p) => ({
        ...p,
        anchor: p.name === "@acme/platform" ? { x: 0, y: 0 } : { x: 0, y: 40 },
      })),
    };
    const l = layoutMap(pinned);
    const [a, b] = [l.packages.get("@acme/platform"), l.packages.get("@acme/org")];
    expect(a && b).toBeTruthy();
    if (a && b) expect(overlap(a, b)).toBe(false);
    const [x, y] = [l.boxes.get("A"), l.boxes.get("B")];
    if (x && y) expect(overlap(x, y)).toBe(false);
  });

  it("keeps room around a box with many arrows, growing with them", () => {
    expect(roomFor(LANE.per)).toBe(0);
    expect(roomFor(LANE.per * 3)).toBe(2 * LANE.width);
    expect(roomFor(1000)).toBe(LANE.max);
    const others = Array.from({ length: 6 }, (_, i) => box(`K${i}`, "b"));
    const arrows = Array.from(
      { length: 24 },
      (_, i) => [`l${i}`, "Hub", `K${i % 6}`] as [string, string, string],
    );
    const l = layoutMap(mapOf([box("Hub", "b"), ...others], arrows));
    const hub = l.boxes.get("Hub");
    expect(hub).toBeDefined();
    if (hub === undefined) return;
    const room = roomFor(24 + 0) - BOX.gap;
    const grown = {
      x: hub.x - room,
      y: hub.y - room,
      width: hub.width + 2 * room,
      height: hub.height + 2 * room,
    };
    for (const o of others) {
      const r = l.boxes.get(o.name);
      if (r) expect(overlap(grown, r)).toBe(false);
    }
  });

  it("puts the packages that link to each other side by side around the hub", () => {
    const names = ["@a/hub", ...Array.from({ length: 6 }, (_, i) => `@a/p${i}`)];
    const map = {
      ...mapOf(
        names.map((n) => box(n.slice(3), n.slice(3), { pkg: n })),
        [
          ...names.slice(1).map((n) => [`to${n}`, n.slice(3), "hub"] as [string, string, string]),
          ["p0p3", "p0", "p3"],
          ["p1p4", "p1", "p4"],
        ],
        names.map((n) => [n.slice(3), n] as [string, string]),
      ),
      packages: names.map((name) => ({ name, own: true, readme: "" })),
    };
    const l = layoutMap(map, "@a/hub");
    const middle = (n: string) => {
      const r = l.packages.get(n);
      return r ? { x: r.x + r.width / 2, y: r.y + r.height / 2 } : { x: 0, y: 0 };
    };
    const dist = (a: string, b: string) =>
      Math.hypot(middle(a).x - middle(b).x, middle(a).y - middle(b).y);
    for (const [a, b] of [
      ["@a/p0", "@a/p3"],
      ["@a/p1", "@a/p4"],
    ] as const) {
      const others = names.slice(1).filter((n) => n !== a && n !== b);
      expect(Math.min(...others.map((n) => dist(a, n)))).toBeGreaterThanOrEqual(dist(a, b) - 1);
    }
  });
});
