// @vitest-environment node
import { describe, expect, it } from "vitest";

import { box, mapOf } from "./fixture.test-helpers";
import {
  arcPointsOf,
  fileNamesOf,
  placeLabels,
  cameraOf,
  cellGapOf,
  centreOf,
  cornersOf,
  drawnRadiusOf,
  GAP,
  HEX,
  hexDistance,
  layoutHex,
  LIFT,
  liftOf,
  neighboursOf,
  PERSPECTIVE,
  placeNames,
  type Cell,
  type CellOnScreen,
  type Frame,
  type NameToPlace,
  zoomLevelOf,
  insetCornersOf,
} from "./hex";

const key = (c: Cell) => `${c.q},${c.r}`;

const sample = (() => {
  const boxes = [
    ...["Account", "Device", "Phone", "Contact", "Block"].map((n) =>
      box(n, "accounts", { pkg: "@v/core" }),
    ),
    ...["Chat", "Message", "Member"].map((n) => box(n, "chats", { pkg: "@v/core" })),
    ...["Wallet", "Transfer"].map((n) => box(n, "pay", { pkg: "@v/pay" })),
    ...["Bot", "BotMessage"].map((n) => box(n, "bots", { pkg: "@v/bots" })),
  ];
  return {
    ...mapOf(
      boxes,
      [
        ["owns", "Account", "Device"],
        ["has", "Account", "Phone"],
        ["of", "Contact", "Account"],
        ["blocks", "Block", "Account"],
        ["in", "Message", "Chat"],
        ["member", "Member", "Chat"],
        ["who", "Member", "Account"],
        ["wallet", "Wallet", "Account"],
        ["from", "Transfer", "Wallet"],
        ["botOf", "Bot", "Account"],
        ["sent", "BotMessage", "Bot"],
        ["to", "BotMessage", "Chat"],
      ],
      [
        ["accounts", "@v/core"],
        ["chats", "@v/core"],
        ["pay", "@v/pay"],
        ["bots", "@v/bots"],
      ],
    ),
  };
})();

describe("layoutHex", () => {
  const l = layoutHex(sample, "@v/core");

  it("gives every definition a cell of its own", () => {
    expect(l.cells.size).toBe(sample.boxes.length);
    expect(new Set([...l.cells.values()].map(key)).size).toBe(sample.boxes.length);
  });

  it("keeps GAP empty cells between packages", () => {
    for (const [n, c] of l.cells)
      for (const [m, d] of l.cells)
        if (l.owner.get(n)?.pkg !== l.owner.get(m)?.pkg)
          expect(hexDistance(c, d)).toBeGreaterThan(GAP);
  });

  it("keeps each file one connected area", () => {
    for (const file of ["accounts", "chats", "pay", "bots"]) {
      const mine = [...l.cells].filter(([n]) => l.owner.get(n)?.file === file).map(([, c]) => c);
      const keys = new Set(mine.map(key));
      const first = mine[0];
      if (first === undefined) throw new Error(`no cells in ${file}`);
      const seen = new Set([key(first)]);
      const todo = [first];
      for (let c = todo.pop(); c !== undefined; c = todo.pop()) {
        for (const m of neighboursOf(c))
          if (keys.has(key(m)) && !seen.has(key(m))) {
            seen.add(key(m));
            todo.push(m);
          }
      }
      expect(seen.size).toBe(mine.length);
    }
  });

  it("puts a definition next to the one it links to, inside its file", () => {
    const at = (n: string): Cell => {
      const c = l.cells.get(n);
      if (c === undefined) throw new Error(`no cell for ${n}`);
      return c;
    };
    expect(hexDistance(at("Account"), at("Device"))).toBe(1);
    expect(hexDistance(at("Transfer"), at("Wallet"))).toBe(1);
  });

  it("gives the same cells for the same map", () => {
    expect([...layoutHex(structuredClone(sample), "@v/core").cells]).toEqual([...l.cells]);
  });
});

describe("placeNames", () => {
  // Two packages side by side, a gap of 40 pixels between them; the left one's name is wider
  // than its area, so centred above it, it would reach over the other.
  const cells: CellOnScreen[] = [
    ...[0, 1, 2].map((i) => ({ pkg: "@a/left", x: 100, y: 100 + i * 40, r: 20 })),
    ...[0, 1, 2].map((i) => ({ pkg: "@a/right", x: 160, y: 80 + i * 40, r: 20 })),
  ];
  const area = (pkg: string): Frame => {
    const mine = cells.filter((c) => c.pkg === pkg);
    return {
      left: Math.min(...mine.map((c) => c.x - c.r)),
      right: Math.max(...mine.map((c) => c.x + c.r)),
      top: Math.min(...mine.map((c) => c.y - c.r)),
      bottom: Math.max(...mine.map((c) => c.y + c.r)),
    };
  };
  const names: NameToPlace[] = ["@a/left", "@a/right"].map((pkg) => ({
    pkg,
    width: 120,
    height: 16,
    area: area(pkg),
  }));
  const placed = placeNames(names, cells, { width: 400, height: 300 }, 8);

  it("gives every package on the screen a place", () => {
    expect([...placed.keys()].sort()).toEqual(["@a/left", "@a/right"]);
  });

  it("keeps every name off the cells of other packages and off other names", () => {
    const frames = names.map((n) => {
      const at = placed.get(n.pkg) ?? { x: 0, y: 0 };
      return { n, left: at.x - 60, right: at.x + 60, top: at.y - 8, bottom: at.y + 8 };
    });
    for (const f of frames) {
      for (const c of cells.filter((other) => other.pkg !== f.n.pkg)) {
        const dx = Math.max(f.left - c.x, 0, c.x - f.right);
        const dy = Math.max(f.top - c.y, 0, c.y - f.bottom);
        expect(Math.hypot(dx, dy)).toBeGreaterThanOrEqual(c.r);
      }
    }
    const [f, g] = frames;
    if (f && g)
      expect(f.right <= g.left || g.right <= f.left || f.bottom <= g.top || g.bottom <= f.top).toBe(
        true,
      );
  });
});

describe("cellGapOf", () => {
  it("leaves no room between cells when zoomed out", () => {
    expect(cellGapOf(0.3)).toBe(0);
  });

  it("opens more room the further one zooms in", () => {
    const gaps = [0.5, 0.8, 1.1, 1.5].map((k) => cellGapOf(k));
    for (let i = 1; i < gaps.length; i++) expect(gaps[i]).toBeGreaterThan(gaps[i - 1] ?? 0);
  });

  it("draws neighbours exactly that far apart, edge to edge", () => {
    const k = 1.2;
    const a = cornersOf({ q: 0, r: 0 }, HEX.radius, drawnRadiusOf(k));
    const b = centreOf({ q: 1, r: 0 });
    // The right edge of the first cell runs between its corners 1 and 2.
    const edge = ((a[1]?.x ?? 0) + (a[2]?.x ?? 0)) / 2;
    const theirs = b.x - (drawnRadiusOf(k) * Math.sqrt(3)) / 2;
    expect(theirs - edge).toBeCloseTo(cellGapOf(k), 6);
  });
});

describe("liftOf", () => {
  it("raises a cell with more links higher, between the least and the most", () => {
    const heights = [0, 1, 4, 20].map((n) => liftOf(n, 20, 100));
    expect(heights[0]).toBeCloseTo(LIFT.least * 100);
    expect(heights[3]).toBeCloseTo(LIFT.most * 100);
    for (let i = 1; i < heights.length; i++)
      expect(heights[i]).toBeGreaterThan(heights[i - 1] ?? 0);
  });
});

describe("cameraOf", () => {
  const see = cameraOf({ x: 0, y: 0, halfDepth: 500 });

  it("draws the far edge of the board smaller than the near edge, by PERSPECTIVE.far", () => {
    expect(see({ x: 0, y: -500 }).s / see({ x: 0, y: 500 }).s).toBeCloseTo(PERSPECTIVE.far, 6);
  });

  it("draws the far side above the near side, and depth shorter than width", () => {
    const far = see({ x: 0, y: -500 });
    const near = see({ x: 0, y: 500 });
    expect(far.y).toBeLessThan(near.y);
    expect(near.y - far.y).toBeLessThan(1000);
  });

  it("draws a raised point higher on the screen than the board under it", () => {
    expect(see({ x: 100, y: 100 }, 40).y).toBeLessThan(see({ x: 100, y: 100 }).y);
  });
});

describe("arcPointsOf", () => {
  const points = arcPointsOf({ x: 0, y: 0 }, { x: 400, y: 0 }, 10, 20, 0.25, 50);

  it("leaves out the parts over the two cells", () => {
    for (const { p } of points) {
      expect(Math.hypot(p.x, p.y)).toBeGreaterThanOrEqual(50);
      expect(Math.hypot(p.x - 400, p.y)).toBeGreaterThanOrEqual(50);
    }
  });

  it("rises highest in the middle, above both ends", () => {
    const top = Math.max(...points.map((q) => q.z));
    expect(top).toBeGreaterThan(20);
    expect(points[0]?.z ?? 0).toBeLessThan(top);
    expect(points.at(-1)?.z ?? 0).toBeLessThan(top);
  });
});

describe("fileNamesOf", () => {
  it("leaves out the folders every file shares, and .of.yaml", () => {
    const names = fileNamesOf(["defs/accounts.of.yaml", "defs/actions/chats.of.yaml"]);
    expect([...names.values()]).toEqual(["accounts", "actions/chats"]);
  });

  it("keeps a lone file's name", () => {
    expect([...fileNamesOf(["defs/pay.of.yaml"]).values()]).toEqual(["pay"]);
  });
});

describe("placeLabels", () => {
  // Five labels that would all sit on one point, and a frame taken just above it.
  const labels = ["a", "b", "c", "d", "e"].map((name) => ({
    key: name,
    width: 60,
    height: 10,
    x: 200,
    y: 150,
  }));
  const taken = [{ left: 150, right: 250, top: 120, bottom: 138 }];
  const placed = placeLabels(labels, taken, { width: 400, height: 300 });
  const frameOf = (at: { x: number; y: number }) => ({
    left: at.x - 30,
    right: at.x + 30,
    top: at.y - 5,
    bottom: at.y + 5,
  });

  it("places every label that has room, near its point", () => {
    expect(placed.size).toBe(5);
    for (const at of placed.values()) expect(Math.hypot(at.x - 200, at.y - 150)).toBeLessThan(120);
  });

  it("lets no label overlap another, or what is taken", () => {
    const frames = [...placed.values()].map(frameOf);
    const overlaps = (f: (typeof frames)[number], g: (typeof frames)[number]) =>
      f.left < g.right && g.left < f.right && f.top < g.bottom && g.top < f.bottom;
    frames.forEach((f, i) => {
      for (const g of frames.slice(i + 1)) expect(overlaps(f, g)).toBe(false);
      for (const g of taken) expect(overlaps(f, g)).toBe(false);
    });
  });
});

describe("layoutHex with folders", () => {
  // One package: four files in its top folder, three in a folder below it, linked across.
  const files = [
    "accounts",
    "chats",
    "calls",
    "safety",
    "actions/accounts",
    "actions/chats",
    "actions/calls",
  ];
  const boxes = files.flatMap((f) =>
    [0, 1, 2].map((j) => box(`${f.replace("/", "_")}${j}`, f, { pkg: "@v/core" })),
  );
  const map = mapOf(
    boxes,
    files
      .slice(4)
      .map(
        (f, i) =>
          [`l${i}`, `${f.replace("/", "_")}0`, `${files[i] ?? ""}0`] as [string, string, string],
      ),
    files.map((f) => [f, "@v/core"] as [string, string]),
  );
  const withFolders = {
    ...map,
    bands: map.bands.map((b) => ({
      ...b,
      file: `defs/${b.id}.of.yaml`,
      folder: b.id.includes("/") ? "defs/actions" : "defs",
    })),
  };
  const l = layoutHex(withFolders, "@v/core");

  it("keeps each folder one connected area", () => {
    for (const inActions of [true, false]) {
      const mine = [...l.cells]
        .filter(([n]) => (l.owner.get(n)?.file.includes("/") ?? false) === inActions)
        .map(([, c]) => c);
      const keys = new Set(mine.map(key));
      const first = mine[0];
      if (first === undefined) throw new Error("no cells");
      const seen = new Set([key(first)]);
      const todo = [first];
      for (let c = todo.pop(); c !== undefined; c = todo.pop())
        for (const m of neighboursOf(c))
          if (keys.has(key(m)) && !seen.has(key(m))) {
            seen.add(key(m));
            todo.push(m);
          }
      expect(seen.size).toBe(mine.length);
    }
  });
});

describe("zoomLevelOf", () => {
  it("is 0 under 32 pixels of a cell's radius on the screen, 1 under 64, and 2 from there", () => {
    expect(zoomLevelOf(0.3, 64)).toBe(0);
    expect(zoomLevelOf(0.49, 64)).toBe(0);
    expect(zoomLevelOf(0.5, 64)).toBe(1);
    expect(zoomLevelOf(0.99, 64)).toBe(1);
    expect(zoomLevelOf(1, 64)).toBe(2);
    expect(zoomLevelOf(3, 64)).toBe(2);
  });
});

describe("insetCornersOf", () => {
  const c = { q: 0, r: 0 };
  const near = (p: { x: number; y: number }, q: { x: number; y: number } | undefined) =>
    q !== undefined && Math.hypot(p.x - q.x, p.y - q.y) < 1e-9;

  it("keeps the corners where nothing is inset", () => {
    const flat = cornersOf(c, 64);
    insetCornersOf(c, () => 0, 64).forEach((p, i) => expect(near(p, flat[i])).toBe(true));
  });

  it("is the smaller hexagon when every edge is inset alike", () => {
    const inset = 6;
    const smaller = cornersOf(c, 64, 64 - (inset * 2) / Math.sqrt(3));
    insetCornersOf(c, () => inset, 64).forEach((p, i) => expect(near(p, smaller[i])).toBe(true));
  });

  it("moves one edge in and leaves the corners away from it", () => {
    const flat = cornersOf(c, 64);
    const moved = insetCornersOf(c, (d) => (d === 0 ? 6 : 0), 64);
    // Direction 0 is the edge between corners 1 and 2; the others stay.
    for (const i of [0, 3, 4, 5]) expect(near(moved[i] ?? { x: NaN, y: NaN }, flat[i])).toBe(true);
    for (const i of [1, 2]) expect(near(moved[i] ?? { x: NaN, y: NaN }, flat[i])).toBe(false);
  });
});
