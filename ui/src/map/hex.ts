// A prototype of the map on hexagons: every definition takes one hexagonal cell. A package is a
// connected area of cells, with GAP empty cells between it and any other package; the folders of
// a package are areas inside it, and the files of a folder areas inside that. Each definition goes in the free cell nearest the definitions it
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
export const GAP = 4;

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

/**
 * The six corners of a cell, in map units, from the top going clockwise. `size` is the radius
 * the cell is drawn at, which is smaller than its place's `radius` when the cells are drawn apart.
 */
export function cornersOf(
  c: Cell,
  radius: number = HEX.radius,
  size: number = radius,
): { x: number; y: number }[] {
  const m = centreOf(c, radius);
  return Array.from({ length: 6 }, (_, i) => {
    const a = (Math.PI / 180) * (60 * i - 90);
    return { x: m.x + size * Math.cos(a), y: m.y + size * Math.sin(a) };
  });
}

/** How the room between cells grows with zoom: none up to `from`, all of `most` from `full` on */
export const CELL_GAP = { from: 0.4, full: 1.5, most: 0.4 } as const;

/**
 * The room between two neighbouring cells, in map units, at zoom k: none when zoomed out, so the
 * areas read as solid; growing as one zooms in, up to CELL_GAP.most of a cell's radius, so the
 * arrows have room to run between cells. The cells keep their places; only their drawn size
 * changes.
 */
export function cellGapOf(k: number, radius: number = HEX.radius): number {
  const s = Math.min(1, Math.max(0, (k - CELL_GAP.from) / (CELL_GAP.full - CELL_GAP.from)));
  return radius * CELL_GAP.most * s * s * (3 - 2 * s);
}

/**
 * The zoom levels of the hexagon map. Zoom moves smoothly, but what the map shows changes by
 * level. A level is set by how big a cell is on the screen, its radius in pixels, so a level
 * means the same on every map. Level 0, the whole map, lasts while a cell's radius is under 32
 * pixels; level 1, files, while it is under 64; level 2, cells, from there on.
 */
export const ZOOM_LEVELS = [32, 64] as const;

/** The zoom level at zoom k: 0 for the whole map, one more for each step in ZOOM_LEVELS passed */
export function zoomLevelOf(k: number, radius: number = HEX.radius): number {
  const px = radius * k;
  const passed = ZOOM_LEVELS.findIndex((upTo) => px < upTo);
  return passed < 0 ? ZOOM_LEVELS.length : passed;
}

/** The radius a cell is drawn at, at zoom k, so that neighbours stand cellGapOf(k) apart */
export function drawnRadiusOf(k: number, radius: number = HEX.radius): number {
  return radius - cellGapOf(k, radius) / Math.sqrt(3);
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
 * The corners of a cell with each edge moved in toward its middle by inset(d), d the direction of
 * the neighbour across that edge (an index of STEPS). A cell can so pull back from some of its
 * neighbours and still touch the others.
 */
export function insetCornersOf(
  c: Cell,
  inset: (d: number) => number,
  radius: number = HEX.radius,
): { x: number; y: number }[] {
  const corners = cornersOf(c, radius);
  const m = centreOf(c, radius);
  // The inward unit normal of each edge, by the corner it starts from.
  const normalFrom = new Map<number, { x: number; y: number; d: number }>();
  EDGE.forEach(([a, b], d) => {
    const p = corners[a];
    const q = corners[b];
    if (!p || !q) return;
    const x = m.x - (p.x + q.x) / 2;
    const y = m.y - (p.y + q.y) / 2;
    const l = Math.hypot(x, y);
    normalFrom.set(Math.min(a, b) === 0 && Math.max(a, b) === 5 ? 5 : Math.min(a, b), {
      x: x / l,
      y: y / l,
      d: inset(d),
    });
  });
  return corners.map((p, i) => {
    // Corner i is where the edge from corner i - 1 meets the edge from corner i; it moves to where
    // the two moved edges meet.
    const n1 = normalFrom.get((i + 5) % 6);
    const n2 = normalFrom.get(i);
    if (!n1 || !n2) return p;
    const det = n1.x * n2.y - n1.y * n2.x;
    const vx = (n1.d * n2.y - n2.d * n1.y) / det;
    const vy = (n1.x * n2.d - n2.x * n1.d) / det;
    return { x: p.x + vx, y: p.y + vy };
  });
}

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
  // The folder of each file, so a folder's files are placed together.
  const folderOfFile = new Map(
    map.bands.map((b) => {
      const path = b.file ?? b.title;
      return [b.id, `${b.package}:${b.folder ?? path.split("/").slice(0, -1).join("/")}`] as const;
    }),
  );
  const folderOf = (name: string): string | undefined => {
    const file = owner.get(name)?.file;
    return file === undefined ? undefined : (folderOfFile.get(file) ?? file);
  };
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
    const folder = folderOf(name);
    const folderCells = [...cells].filter(([n]) => folderOf(n) === folder).map(([, c]) => c);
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
    // Next to its file; else next to its folder; else next to its package.
    let candidates = fileCells.length > 0 ? around(fileCells, 1) : [];
    if (candidates.length === 0 && folderCells.length > 0) candidates = around(folderCells, 1);
    if (candidates.length === 0 && pkgCells.length > 0) candidates = around(pkgCells, 1);
    if (candidates.length === 0)
      candidates = taken.size === 0 ? [{ q: 0, r: 0 }] : around([...cells.values()], GAP + 2);
    const fileMid = mid(fileCells);
    const folderMid = mid(folderCells);
    const pkgMid = mid(pkgCells);
    const linked = (links.get(name) ?? []).flatMap((n) => {
      const c = cells.get(n);
      return c ? [c] : [];
    });
    const cost = (c: Cell): number =>
      linked.reduce((s, l) => s + hexDistance(c, l), 0) +
      0.6 * away(c, fileMid) +
      0.45 * away(c, folderMid) +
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
    // Folder by folder, each the one with the most links to what is placed, so a folder's files
    // are placed one after another, next to each other.
    const folderFiles = new Map<string, string[]>();
    for (const f of new Set(boxes.map((b) => b.band))) {
      const folder = folderOfFile.get(f) ?? f;
      folderFiles.set(folder, [...(folderFiles.get(folder) ?? []), f]);
    }
    const folders = [...folderFiles.keys()];
    const folderScore = (folder: string): number =>
      (folderFiles.get(folder) ?? []).reduce((s, f) => s + fileScore(f), 0);
    for (
      let folder = takeBest(folders, folderScore);
      folder !== undefined;
      folder = takeBest(folders, folderScore)
    ) {
      const files = [...(folderFiles.get(folder) ?? [])];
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
  }
  return { cells, owner };
}

/** A rectangle on the screen, in pixels */
export type Frame = {
  readonly left: number;
  readonly right: number;
  readonly top: number;
  readonly bottom: number;
};

/** A name to place for a package: its size on the screen and its area's frame on the screen */
export type NameToPlace = {
  readonly pkg: string;
  readonly width: number;
  readonly height: number;
  readonly area: Frame;
};

/** A cell on the screen, as the circle around it, and its package */
export type CellOnScreen = {
  readonly pkg: string;
  readonly x: number;
  readonly y: number;
  readonly r: number;
};

// The room kept clear around a name, in pixels.
const NAME_MARGIN = 3;

/**
 * Places the names of the packages on the screen so that no name covers a cell of another
 * package, or another name. Larger areas go first. A name tries, in order: just above its area,
 * just below it, then rows inside its own area from the top down, each from the middle outward;
 * it takes the first place that is clear and on the screen. A package whose area is off the
 * screen gets no name. If no place is clear, the name goes inside its own area where it covers
 * the fewest cells of others.
 */
export function placeNames(
  names: readonly NameToPlace[],
  cells: readonly CellOnScreen[],
  view: { readonly width: number; readonly height: number },
  lift: number,
): Map<string, { x: number; y: number }> {
  const placed = new Map<string, { x: number; y: number }>();
  const frames: Frame[] = [];
  const frameOf = (n: NameToPlace, x: number, y: number): Frame => ({
    left: x - n.width / 2 - NAME_MARGIN,
    right: x + n.width / 2 + NAME_MARGIN,
    top: y - n.height / 2 - NAME_MARGIN,
    bottom: y + n.height / 2 + NAME_MARGIN,
  });
  const hitsCell = (f: Frame, c: CellOnScreen): boolean => {
    const dx = Math.max(f.left - c.x, 0, c.x - f.right);
    const dy = Math.max(f.top - c.y, 0, c.y - f.bottom);
    return dx * dx + dy * dy < c.r * c.r;
  };
  const overlaps = (f: Frame, g: Frame): boolean =>
    f.left < g.right && g.left < f.right && f.top < g.bottom && g.top < f.bottom;
  const conflicts = (n: NameToPlace, f: Frame): number =>
    cells.filter((c) => c.pkg !== n.pkg && hitsCell(f, c)).length +
    frames.filter((g) => overlaps(f, g)).length * 100;
  const onScreen = (f: Frame): boolean =>
    f.left >= 0 && f.top >= 0 && f.right <= view.width && f.bottom <= view.height;

  const order = [...names].sort(
    (a, b) =>
      (b.area.right - b.area.left) * (b.area.bottom - b.area.top) -
        (a.area.right - a.area.left) * (a.area.bottom - a.area.top) || (a.pkg < b.pkg ? -1 : 1),
  );
  for (const n of order) {
    const a = n.area;
    if (a.right < 0 || a.left > view.width || a.bottom < 0 || a.top > view.height) continue;
    const seen = {
      left: Math.max(a.left, 0),
      right: Math.min(a.right, view.width),
      top: Math.max(a.top, 0),
      bottom: Math.min(a.bottom, view.height),
    };
    const ys = [a.top - lift - n.height / 2, a.bottom + lift + n.height / 2];
    for (let y = seen.top + n.height / 2 + NAME_MARGIN; y <= seen.bottom; y += n.height) ys.push(y);
    // Every place keeps the whole name on the screen.
    const onX = (x: number): number =>
      Math.min(Math.max(x, n.width / 2 + NAME_MARGIN), view.width - n.width / 2 - NAME_MARGIN);
    const middle = onX((seen.left + seen.right) / 2);
    const xs = [middle];
    for (let d = n.height; middle - d >= seen.left - n.width / 2; d += n.height)
      xs.push(onX(middle - d), onX(middle + d));
    let found: { x: number; y: number } | undefined;
    for (const y of ys) {
      for (const x of xs) {
        const f = frameOf(n, x, y);
        if (onScreen(f) && conflicts(n, f) === 0) {
          found = { x, y };
          break;
        }
      }
      if (found) break;
    }
    if (found === undefined) {
      let best = Infinity;
      for (const y of ys.slice(2))
        for (const x of xs) {
          const f = frameOf(n, x, y);
          const v = conflicts(n, f) + (onScreen(f) ? 0 : 1000);
          if (v < best) {
            best = v;
            found = { x, y };
          }
        }
    }
    if (found === undefined) continue;
    placed.set(n.pkg, found);
    frames.push(frameOf(n, found.x, found.y));
  }
  return placed;
}

/** How high a raised cell stands: a share of its drawn radius, by its links */
export const LIFT = { least: 0.3, most: 0.9 } as const;

/**
 * How high a raised cell stands, in map units: by its number of links against the most any
 * cell has, on a square root so a few links already show; at least LIFT.least of its radius.
 */
export function liftOf(links: number, mostLinks: number, radius: number): number {
  const share = mostLinks > 0 ? Math.sqrt(Math.min(links, mostLinks) / mostLinks) : 0;
  return radius * (LIFT.least + (LIFT.most - LIFT.least) * share);
}

type Point = { readonly x: number; readonly y: number };

/** A point of the board seen through the camera: where it is drawn, and how much it is scaled */
export type Seen = { readonly x: number; readonly y: number; readonly s: number };

/**
 * The camera of the 2.5D board, as in a photo of a board game on a table: looking down at the
 * board from `elevation` degrees above it, from in front, close enough that its far edge looks
 * `far` times as wide as its near edge.
 */
export const PERSPECTIVE = { elevation: 50, far: 0.82 } as const;

/**
 * Sees the board through the camera. `board` is the board's middle and its half depth, in map
 * units; a point at height z above the board is drawn where the camera sees it, in map units
 * around the same middle, with the scale it has there. The board's far side, at the top, is
 * smaller than its near side.
 */
export function cameraOf(board: {
  readonly x: number;
  readonly y: number;
  readonly halfDepth: number;
}): (p: Point, z?: number) => Seen {
  const a = (PERSPECTIVE.elevation * Math.PI) / 180;
  const sin = Math.sin(a);
  const cos = Math.cos(a);
  const distance = (board.halfDepth * cos * (1 + PERSPECTIVE.far)) / (1 - PERSPECTIVE.far);
  return (p, z = 0) => {
    const dy = p.y - board.y;
    const s = distance / (distance - dy * cos - z * sin);
    return { x: board.x + (p.x - board.x) * s, y: board.y + (dy * sin - z * cos) * s, s };
  };
}

/**
 * An arrow as an arc in the air, from a point at height `zFrom` to one at `zTo`: points along
 * it, each with its height. It rises `rise` times its length above the straight line, at its
 * middle, and leaves out the parts within `cut` of either end, measured along the board, so it
 * leaves from the edge of one cell and lands on the edge of the other.
 */
export function arcPointsOf(
  from: Point,
  to: Point,
  zFrom: number,
  zTo: number,
  rise: number,
  cut: number,
  steps = 32,
): { p: Point; z: number }[] {
  const length = Math.hypot(to.x - from.x, to.y - from.y);
  const out: { p: Point; z: number }[] = [];
  for (let i = 0; i <= steps; i++) {
    const t = i / steps;
    const p = { x: from.x + (to.x - from.x) * t, y: from.y + (to.y - from.y) * t };
    if (Math.hypot(p.x - from.x, p.y - from.y) < cut) continue;
    if (Math.hypot(p.x - to.x, p.y - to.y) < cut) continue;
    out.push({ p, z: zFrom + (zTo - zFrom) * t + 4 * rise * length * t * (1 - t) });
  }
  return out;
}

/** A small label to place near a point on the screen: its size, and where it would rather be */
export type LabelToPlace = {
  readonly key: string;
  readonly width: number;
  readonly height: number;
  readonly x: number;
  readonly y: number;
};

/**
 * Places small labels on the screen near the points they name, so that none overlaps another or
 * any of `taken`, and each is whole on the screen. Labels go in the order given; each tries its
 * point first, then rows above and below it, each from the middle outward. A label with no clear
 * place near its point is left out.
 */
export function placeLabels(
  labels: readonly LabelToPlace[],
  taken: readonly Frame[],
  view: { readonly width: number; readonly height: number },
): Map<string, { x: number; y: number }> {
  const placed = new Map<string, { x: number; y: number }>();
  const frames: Frame[] = [...taken];
  const overlaps = (f: Frame, g: Frame): boolean =>
    f.left < g.right && g.left < f.right && f.top < g.bottom && g.top < f.bottom;
  for (const l of labels) {
    const row = l.height + 2;
    const rows = [0, -1, 1, -2, 2, -3, 3, -4, 4].map((i) => i * row);
    const columns = [0, -0.5, 0.5, -1, 1].map((i) => i * (l.width + 6));
    let found: Frame | undefined;
    for (const dy of rows) {
      for (const dx of columns) {
        const x = l.x + dx;
        const y = l.y + dy;
        const f = {
          left: x - l.width / 2 - 2,
          right: x + l.width / 2 + 2,
          top: y - l.height / 2 - 1,
          bottom: y + l.height / 2 + 1,
        };
        const whole = f.left >= 0 && f.top >= 0 && f.right <= view.width && f.bottom <= view.height;
        if (whole && !frames.some((g) => overlaps(f, g))) {
          found = f;
          placed.set(l.key, { x, y });
          break;
        }
      }
      if (found) break;
    }
    if (found) frames.push(found);
  }
  return placed;
}

/**
 * The names of a package's files, by the path inside the package: the folders all of them share
 * are left out, and so is `.of.yaml`, so `defs/actions/chats.of.yaml` is `actions/chats` when
 * every file is under `defs/`.
 */
export function fileNamesOf(paths: readonly string[]): Map<string, string> {
  const folders = paths.map((p) => p.split("/").slice(0, -1));
  const first = folders[0] ?? [];
  let shared = first.length;
  for (const f of folders) {
    let i = 0;
    while (i < shared && f[i] === first[i]) i++;
    shared = i;
  }
  return new Map(
    paths.map((p) => [
      p,
      p
        .split("/")
        .slice(shared)
        .join("/")
        .replace(/\.of\.ya?ml$/, ""),
    ]),
  );
}
