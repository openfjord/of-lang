// A prototype of the map on hexagons: every definition takes one hexagonal cell. A package is a
// connected area of cells, with GAP empty cells between it and any other package; the files of a
// package are areas inside it. Each definition goes in the free cell nearest the definitions it
// links to, so linked definitions sit close; nothing placed moves to make room. Pure functions:
// the same map gives the same cells.
//
// Cells use axial coordinates (q, r) on pointy-top hexagons.
import type { MapData } from "./layout";

/** The radius of a cell, from its middle to a corner, in map units */
export const HEX = { radius: 64 } as const;

export type Cell = { readonly q: number; readonly r: number };

export type HexLayout = {
  /** The cell of each definition, by name */
  readonly cells: ReadonlyMap<string, Cell>;
  /** The package and the file of each definition, by name */
  readonly owner: ReadonlyMap<string, { readonly pkg: string; readonly file: string }>;
};

const STEPS: readonly Cell[] = [
  { q: 1, r: 0 },
  { q: 1, r: -1 },
  { q: 0, r: -1 },
  { q: -1, r: 0 },
  { q: -1, r: 1 },
  { q: 0, r: 1 },
];

/** The number of empty cells between two packages, at least */
export const GAP = 2;

const keyOf = (c: Cell): string => `${c.q},${c.r}`;

// The cells within `reach` steps of a cell, not counting the cell itself.
function withinOf(c: Cell, reach: number): Cell[] {
  const out: Cell[] = [];
  for (let dq = -reach; dq <= reach; dq++)
    for (let dr = Math.max(-reach, -dq - reach); dr <= Math.min(reach, -dq + reach); dr++)
      if (dq !== 0 || dr !== 0) out.push({ q: c.q + dq, r: c.r + dr });
  return out;
}

/** The six cells around a cell, starting east and going counterclockwise. */
export function neighboursOf(c: Cell): Cell[] {
  return STEPS.map((s) => ({ q: c.q + s.q, r: c.r + s.r }));
}

/** The number of steps between two cells. */
export function hexDistance(a: Cell, b: Cell): number {
  const dq = a.q - b.q;
  const dr = a.r - b.r;
  return (Math.abs(dq) + Math.abs(dr) + Math.abs(dq + dr)) / 2;
}

/** The middle of a cell, in map units. */
export function centreOf(c: Cell, radius: number = HEX.radius): { x: number; y: number } {
  return { x: radius * Math.sqrt(3) * (c.q + c.r / 2), y: radius * 1.5 * c.r };
}

/** The six corners of a cell, in map units, from the top going clockwise. */
export function cornersOf(c: Cell, radius: number = HEX.radius): { x: number; y: number }[] {
  const m = centreOf(c, radius);
  return Array.from({ length: 6 }, (_, i) => {
    const a = (Math.PI / 180) * (60 * i - 90);
    return { x: m.x + radius * Math.cos(a), y: m.y + radius * Math.sin(a) };
  });
}

// The corners of the edge that a cell shares with its neighbour in direction d (an index of
// STEPS), as indexes of cornersOf.
const EDGE: readonly (readonly [number, number])[] = [
  [1, 2],
  [0, 1],
  [5, 0],
  [4, 5],
  [3, 4],
  [2, 3],
];

/**
 * The edges where a cell meets a cell of another area, or no cell: for drawing the borders of
 * files and packages. `areaOf` names the area of a cell, or undefined for an empty one.
 */
export function bordersOf(
  cells: Iterable<Cell>,
  areaOf: (c: Cell) => string | undefined,
  radius: number = HEX.radius,
): { x1: number; y1: number; x2: number; y2: number }[] {
  const out: { x1: number; y1: number; x2: number; y2: number }[] = [];
  for (const c of cells) {
    const mine = areaOf(c);
    const corners = cornersOf(c, radius);
    neighboursOf(c).forEach((n, d) => {
      const theirs = areaOf(n);
      // An edge between two cells of different areas is drawn once, from the cell whose key sorts
      // first; an edge onto nothing is always drawn.
      if (theirs === mine) return;
      if (theirs !== undefined && keyOf(n) < keyOf(c)) return;
      const [i, j] = EDGE[d] ?? [0, 1];
      const a = corners[i];
      const b = corners[j];
      if (a && b) out.push({ x1: a.x, y1: a.y, x2: b.x, y2: b.y });
    });
  }
  return out;
}

/**
 * Places every definition of the map in a cell. Packages go one at a time, the hub first and
 * then the package with the most links to those placed; inside a package, its files the same
 * way, and inside a file, its definitions. Each definition takes, among the free cells next to
 * its file (or its package, or, for a package's first, near the map), the one nearest the
 * definitions it links to, with a pull toward the middle of its file and its package so areas
 * stay round.
 */
export function layoutHex(map: MapData, hub?: string): HexLayout {
  const owner = new Map(map.boxes.map((b) => [b.name, { pkg: b.package, file: b.band }] as const));
  const links = new Map<string, string[]>();
  for (const a of map.arrows) {
    if (a.from === a.to || !owner.has(a.from) || !owner.has(a.to)) continue;
    links.set(a.from, [...(links.get(a.from) ?? []), a.to]);
    links.set(a.to, [...(links.get(a.to) ?? []), a.from]);
  }
  const cells = new Map<string, Cell>();
  const taken = new Map<string, string>(); // cell key → definition
  const pkgOfCell = (c: Cell): string | undefined => {
    const name = taken.get(keyOf(c));
    return name === undefined ? undefined : owner.get(name)?.pkg;
  };
  const placedLinks = (name: string): number =>
    (links.get(name) ?? []).filter((n) => cells.has(n)).length;

  // Takes out of a list the item with the highest score; ties go to the earliest.
  const takeBest = (list: string[], score: (n: string) => number): string | undefined => {
    let best = -1;
    let top = -Infinity;
    list.forEach((n, i) => {
      const s = score(n);
      if (s > top) {
        top = s;
        best = i;
      }
    });
    return best < 0 ? undefined : list.splice(best, 1)[0];
  };

  const byPackage = new Map<string, MapData["boxes"]>();
  for (const b of map.boxes) byPackage.set(b.package, [...(byPackage.get(b.package) ?? []), b]);
  const packageNames = [...byPackage.keys()].sort((a, b) =>
    a === hub
      ? -1
      : b === hub
        ? 1
        : (byPackage.get(b)?.length ?? 0) - (byPackage.get(a)?.length ?? 0),
  );
  const mid = (list: readonly Cell[]): { x: number; y: number } | undefined => {
    if (list.length === 0) return undefined;
    const ps = list.map((c) => centreOf(c, 1));
    return {
      x: ps.reduce((s, p) => s + p.x, 0) / ps.length,
      y: ps.reduce((s, p) => s + p.y, 0) / ps.length,
    };
  };
  const away = (c: Cell, p: { x: number; y: number } | undefined): number => {
    if (p === undefined) return 0;
    const m = centreOf(c, 1);
    return Math.hypot(m.x - p.x, m.y - p.y) / Math.sqrt(3);
  };

  const place = (name: string): void => {
    const own = owner.get(name);
    if (own === undefined) return;
    const fileCells = [...cells].filter(([n]) => owner.get(n)?.file === own.file).map(([, c]) => c);
    const pkgCells = [...cells].filter(([n]) => owner.get(n)?.pkg === own.pkg).map(([, c]) => c);
    // A free cell with no cell of another package within GAP steps: packages keep GAP empty
    // cells between them.
    const allowed = (c: Cell): boolean =>
      !taken.has(keyOf(c)) &&
      withinOf(c, GAP).every((n) => {
        const p = pkgOfCell(n);
        return p === undefined || p === own.pkg;
      });
    const around = (list: readonly Cell[], reach: number): Cell[] => {
      const seen = new Map<string, Cell>();
      let ring = [...list];
      for (let step = 0; step < reach; step++) {
        const next: Cell[] = [];
        for (const c of ring)
          for (const n of neighboursOf(c)) {
            const k = keyOf(n);
            if (seen.has(k) || taken.has(k)) continue;
            seen.set(k, n);
            next.push(n);
          }
        ring = next;
      }
      return [...seen.values()].filter(allowed);
    };
    let candidates = fileCells.length > 0 ? around(fileCells, 1) : [];
    if (candidates.length === 0 && pkgCells.length > 0) candidates = around(pkgCells, 1);
    if (candidates.length === 0)
      candidates = taken.size === 0 ? [{ q: 0, r: 0 }] : around([...cells.values()], GAP + 2);
    const fileMid = mid(fileCells);
    const pkgMid = mid(pkgCells);
    const linked = (links.get(name) ?? []).flatMap((n) => {
      const c = cells.get(n);
      return c ? [c] : [];
    });
    const cost = (c: Cell): number =>
      linked.reduce((s, l) => s + hexDistance(c, l), 0) +
      0.6 * away(c, fileMid) +
      0.3 * away(c, pkgMid) +
      (pkgCells.length === 0 ? 0.2 * away(c, { x: 0, y: 0 }) : 0);
    let best: Cell | undefined;
    let bestCost = Infinity;
    for (const c of candidates) {
      const v = cost(c);
      if (
        v < bestCost - 1e-9 ||
        (Math.abs(v - bestCost) <= 1e-9 &&
          best &&
          (c.r < best.r || (c.r === best.r && c.q < best.q)))
      ) {
        best = c;
        bestCost = v;
      }
    }
    if (best === undefined) return;
    cells.set(name, best);
    taken.set(keyOf(best), name);
  };

  const packageScore = (p: string): number =>
    (byPackage.get(p) ?? []).reduce((s, b) => s + placedLinks(b.name), 0);
  const remaining = [...packageNames];
  // The hub first; then, each time, the package with the most links to what is placed.
  for (let next = remaining.shift(); next !== undefined; next = takeBest(remaining, packageScore)) {
    const boxes = byPackage.get(next) ?? [];
    const fileScore = (f: string): number =>
      boxes.filter((b) => b.band === f).reduce((s, b) => s + placedLinks(b.name), 0) +
      boxes.filter((b) => b.band === f).length / 1000;
    const files = [...new Set(boxes.map((b) => b.band))];
    for (let f = takeBest(files, fileScore); f !== undefined; f = takeBest(files, fileScore)) {
      const file = f;
      const all = (n: string): number => (links.get(n) ?? []).length;
      const defs = boxes
        .filter((b) => b.band === file)
        .map((b) => b.name)
        .sort((a, b) => all(b) - all(a) || (a < b ? -1 : 1));
      const score = (n: string): number => placedLinks(n) + all(n) / 1000;
      for (let d = takeBest(defs, score); d !== undefined; d = takeBest(defs, score)) place(d);
    }
  }
  return { cells, owner };
}
