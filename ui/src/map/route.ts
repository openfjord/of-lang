// The routes of a map's arrows. Each arrow runs along the x and y axes, from the middle of a side
// of one box to the middle of a side of the other; when another arrow holds the middle, it takes
// the nearest free place along the same side. It takes the shortest route that passes no box and
// crosses no arrow placed before it, on a grid of lines around the boxes. Arrows that share a line
// then move apart, so none hides another; each label sits clear of boxes, arrows and other labels.
// Pure functions: the same input gives the same output.
import type { components } from "../api/schema.gen";
import { textWidth, type Layout, type Rect } from "./layout";

export type Arrow = components["schemas"]["Arrow"];

export type RoutedArrow = {
  readonly name: string;
  readonly from: string;
  readonly to: string;
  /** An SVG path, from the border of `from` to the tip of the head on the border of `to` */
  readonly d: string;
  /** The tip of the arrowhead, and the way it points, in degrees clockwise from the x axis */
  readonly head: { readonly x: number; readonly y: number; readonly angle: number };
  /** The middle of the label; its text is the arrow's name */
  readonly label: { readonly x: number; readonly y: number };
};

/** What routeArrows needs besides the arrows and the boxes. */
export type RouteOptions = {
  /** More rectangles that no arrow may pass, such as the cards of closed packages */
  readonly obstacles?: readonly Rect[];
  /** How far an arrow runs straight out of a side, and into one */
  readonly lead?: number;
  /** The text of each arrow's label, when it is not the arrow's name */
  readonly labels?: ReadonlyMap<string, string>;
  /** The size of a label, when it is not the default */
  readonly label?: { readonly font: number; readonly pad: number; readonly height: number };
};

// A label: its font, its padding across, and its height around its middle.
export const LABEL = { font: 11, pad: 10, height: 15 } as const;

type Pt = readonly [number, number];
type Side = "top" | "bottom" | "left" | "right";
// Directions on the grid: 0 right, 1 down, 2 left, 3 up.
type Dir = 0 | 1 | 2 | 3;
const DIRS: readonly Dir[] = [0, 1, 2, 3];

const SIDES: readonly Side[] = ["top", "right", "bottom", "left"];
const OUT: Readonly<Record<Side, Dir>> = { right: 0, bottom: 1, left: 2, top: 3 };
const STEP: readonly Pt[] = [
  [1, 0],
  [0, 1],
  [-1, 0],
  [0, -1],
];
/**
 * The length of an arrowhead, and its width: the marker of the map view, 7 times the line's 1.6
 * of stroke, rounded up. No line may pass through a head.
 */
export const HEAD = 12;
/**
 * How close an arrow may pass a box it does not join: more than a head, so a line that runs
 * along a side never passes through the heads on it
 */
const CLEAR = HEAD + 2;
/** How far an arrow runs straight out of a side, by default: past the heads, then it may turn */
const LEAD = CLEAR + 6;
/** The distance between two arrows that run side by side */
const TRACK = 12;
/** The distance between two ends on a side: an arrowhead, 11.2 across, and room between heads */
const SLOT = 18;
/** The radius of a rounded corner, at most */
const CORNER = 10;
// The cost of a bend, in units of length: among routes of the same length, the one with fewer
// bends wins.
const BEND = 4;
// The cost of running on a line that another arrow uses: it then moves apart, so it is cheap.
const SHARE = 3;
// The cost of a crossing in the first sketch of the routes, which only learns the sides and the
// order of the ends: among routes of about the same length, one that crosses none.
const SKETCH_CROSS = 50;
// The cost of crossing another arrow: a detour shorter than this is taken instead.
const CROSS = 4000;
// The weight on the estimate of the distance left: just over 1, so that among routes of the
// same length the search follows one, instead of trying them all. Routes stay within 0.1% of
// the shortest.
const TIE = 1.001;

const centre = (b: Rect): Pt => [b.x + b.width / 2, b.y + b.height / 2];
const dist = (a: Pt, b: Pt): number => Math.hypot(b[0] - a[0], b[1] - a[1]);
const round = (v: number): number => Math.round(v * 100) / 100;
const fmt = (p: Pt): string => `${round(p[0])},${round(p[1])}`;

// The places along a side where ends may sit: its middle first, then outward by SLOT each way.
function slotsOf(b: Rect, side: Side): number[] {
  const horizontal = side === "top" || side === "bottom";
  const mid = horizontal ? b.x + b.width / 2 : b.y + b.height / 2;
  const half = (horizontal ? b.width : b.height) / 2 - SLOT / 2;
  const out = [mid];
  for (let k = 1; k * SLOT <= half; k++) out.push(mid - k * SLOT, mid + k * SLOT);
  return out;
}

// The point on the border at a place along a side, one unit outside the box.
function portAt(b: Rect, side: Side, v: number): Pt {
  if (side === "left") return [b.x - 1, v];
  if (side === "right") return [b.x + b.width + 1, v];
  return [v, side === "top" ? b.y - 1 : b.y + b.height + 1];
}

function stubOf(p: Pt, side: Side, lead: number): Pt {
  const s = STEP[OUT[side]] ?? [0, 0];
  return [p[0] + s[0] * (lead - 1), p[1] + s[1] * (lead - 1)];
}

const sorted = (values: Iterable<number>): number[] =>
  [...new Set([...values].map(round))].sort((a, b) => a - b);

// The index of a value in a sorted list, or -1.
// The line nearest to v, if one lies within half a TRACK of it.
function indexOf(list: readonly number[], v: number): number {
  const i = lowerBound(list, v);
  let best = -1;
  for (const k of [i - 1, i]) {
    const m = list[k];
    if (m === undefined || Math.abs(m - v) > TRACK / 2) continue;
    if (best < 0 || Math.abs(m - v) < Math.abs((list[best] ?? 0) - v)) best = k;
  }
  return best;
}

// The lines of a grid: every exact line, and the loose lines merged where they lie within half a
// TRACK of each other or of an exact line, so routes make no tiny jogs between them.
function linesOf(exact: readonly number[], loose: readonly number[]): number[] {
  const fixed = sorted(exact);
  const out = [...fixed];
  const near = (v: number): boolean => {
    const i = indexOf(fixed, v);
    return i >= 0;
  };
  let cluster: number[] = [];
  const flush = (): void => {
    if (cluster.length === 0) return;
    const v = round(cluster.reduce((s, c) => s + c, 0) / cluster.length);
    if (!near(v)) out.push(v);
    cluster = [];
  };
  for (const v of sorted(loose)) {
    if (near(v)) continue;
    if (cluster.length > 0 && v - (cluster[0] ?? v) > TRACK / 2) flush();
    cluster.push(v);
  }
  flush();
  return sorted(out);
}

// The first index whose value is at least v.
function lowerBound(list: readonly number[], v: number): number {
  let lo = 0;
  let hi = list.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if ((list[mid] ?? 0) < v) lo = mid + 1;
    else hi = mid;
  }
  return lo;
}

// A grid of lines: the lines just outside each box, and through each place an end may sit. A
// node, or a stretch between two nodes, is free when no box, grown by CLEAR, covers it.
type Grid = {
  readonly xs: readonly number[];
  readonly ys: readonly number[];
  /** Whether the node (i, j) is free, at j * xs.length + i */
  readonly node: Uint8Array;
  /** Whether the stretch from node (i, j) to (i + 1, j) is free */
  readonly right: Uint8Array;
  /** Whether the stretch from node (i, j) to (i, j + 1) is free */
  readonly down: Uint8Array;
};

function gridOf(boxes: readonly Rect[], xs: readonly number[], ys: readonly number[]): Grid {
  const nx = xs.length;
  const ny = ys.length;
  const node = new Uint8Array(nx * ny).fill(1);
  const right = new Uint8Array(nx * ny).fill(1);
  const down = new Uint8Array(nx * ny).fill(1);
  for (const b of boxes) {
    const x0 = b.x - CLEAR;
    const x1 = b.x + b.width + CLEAR;
    const y0 = b.y - CLEAR;
    const y1 = b.y + b.height + CLEAR;
    const i0 = lowerBound(xs, x0);
    const j0 = lowerBound(ys, y0);
    for (let j = j0; j < ny && (ys[j] ?? 0) < y1; j++) {
      if ((ys[j] ?? 0) <= y0) continue;
      // Nodes strictly inside, and stretches along x that enter the box.
      for (let i = i0; i < nx && (xs[i] ?? 0) < x1; i++)
        if ((xs[i] ?? 0) > x0) node[j * nx + i] = 0;
      for (let i = Math.max(0, i0 - 1); i < nx - 1 && (xs[i] ?? 0) < x1; i++)
        if ((xs[i + 1] ?? 0) > x0) right[j * nx + i] = 0;
    }
    for (let i = i0; i < nx && (xs[i] ?? 0) < x1; i++) {
      if ((xs[i] ?? 0) <= x0) continue;
      for (let j = Math.max(0, j0 - 1); j < ny - 1 && (ys[j] ?? 0) < y1; j++)
        if ((ys[j + 1] ?? 0) > y0) down[j * nx + i] = 0;
    }
  }
  return { xs, ys, node, right, down };
}

// A binary heap of states by cost.
class Heap {
  private readonly keys: number[] = [];
  private readonly items: number[] = [];
  get size(): number {
    return this.items.length;
  }
  push(key: number, item: number): void {
    const k = this.keys;
    const it = this.items;
    let i = it.length;
    k.push(key);
    it.push(item);
    while (i > 0) {
      const p = (i - 1) >> 1;
      if ((k[p] ?? 0) <= key) break;
      k[i] = k[p] ?? 0;
      it[i] = it[p] ?? 0;
      i = p;
    }
    k[i] = key;
    it[i] = item;
  }
  pop(): number {
    const k = this.keys;
    const it = this.items;
    const top = it[0] ?? 0;
    const lastK = k.pop() ?? 0;
    const lastI = it.pop() ?? 0;
    const n = it.length;
    if (n === 0) return top;
    let i = 0;
    for (;;) {
      const l = 2 * i + 1;
      if (l >= n) break;
      const r = l + 1;
      const c = r < n && (k[r] ?? 0) < (k[l] ?? 0) ? r : l;
      if ((k[c] ?? 0) >= lastK) break;
      k[i] = k[c] ?? 0;
      it[i] = it[c] ?? 0;
      i = c;
    }
    k[i] = lastK;
    it[i] = lastI;
    return top;
  }
}

// An end that a route may start or finish at: the port on the border, the stub where the route
// joins the grid, and the place along the side.
// A route on the grid: its ends, the nodes it passes and its points.
type Found = {
  readonly start: End;
  readonly finish: End;
  readonly nodes: readonly number[];
  readonly stubs: boolean;
  readonly pts: Pt[];
};

type End = {
  readonly side: Side;
  readonly slot: number;
  readonly port: Pt;
  readonly stub: Pt;
  /** What it costs to use this end, on top of the route: a full side costs a crossing */
  readonly extra?: number;
};

// The search's memory for one grid, kept between searches: a state's cost counts only when its
// stamp is the current search's.
type Memo = {
  readonly cost: Float64Array;
  readonly back: Int32Array;
  readonly stamp: Uint32Array;
  readonly done: Uint32Array;
  readonly origin: Int32Array;
  now: number;
};

function memoOf(size: number): Memo {
  return {
    cost: new Float64Array(size * 4),
    back: new Int32Array(size * 4),
    stamp: new Uint32Array(size * 4),
    done: new Uint32Array(size * 4),
    origin: new Int32Array(size * 4),
    now: 0,
  };
}

type Use = {
  /** Routes that pass each node along x, and along y */
  readonly h: Uint16Array;
  readonly v: Uint16Array;
  /** Routes on each stretch to the right, and down */
  readonly right: Uint16Array;
  readonly down: Uint16Array;
};

// The shortest route on the grid from one of the starts to one of the finishes. A start leaves
// its side outward; a finish is reached moving into its side. Crossing a route already placed
// costs CROSS, running on its line costs SHARE, and each bend costs BEND.
function search(
  g: Grid,
  memo: Memo,
  use: Use,
  room: ((edge: number, along: boolean) => number) | undefined,
  starts: readonly End[],
  finishes: readonly End[],
  avoid?: Uint8Array,
): { start: End; finish: End; nodes: number[] } | undefined {
  const nx = g.xs.length;
  const node = (p: Pt): number => {
    const i = indexOf(g.xs, p[0]);
    const j = indexOf(g.ys, p[1]);
    return i < 0 || j < 0 ? -1 : j * nx + i;
  };
  const goal = new Map<number, End>();
  for (const f of finishes) {
    const n = node(f.stub);
    if (n >= 0 && g.node[n] && !goal.has(n)) goal.set(n, f);
  }
  if (goal.size === 0) return undefined;
  const goals = [...goal.keys()].map((n): Pt => [g.xs[n % nx] ?? 0, g.ys[Math.floor(n / nx)] ?? 0]);
  const h = (n: number): number => {
    const x = g.xs[n % nx] ?? 0;
    const y = g.ys[Math.floor(n / nx)] ?? 0;
    let best = Infinity;
    for (const [gx, gy] of goals) best = Math.min(best, Math.abs(x - gx) + Math.abs(y - gy));
    return best;
  };
  memo.now++;
  const now = memo.now;
  const costOf = (s: number): number =>
    memo.stamp[s] === now ? (memo.cost[s] ?? Infinity) : Infinity;
  const heap = new Heap();
  starts.forEach((s, k) => {
    const n = node(s.stub);
    if (n < 0 || !g.node[n]) return;
    const state = n * 4 + OUT[s.side];
    const c = dist(s.port, s.stub) + (s.extra ?? 0);
    if (c < costOf(state)) {
      memo.cost[state] = c;
      memo.stamp[state] = now;
      memo.back[state] = -1;
      memo.origin[state] = k;
      heap.push(c + h(n) * TIE, state);
    }
  });
  while (heap.size > 0) {
    const state = heap.pop();
    if (memo.done[state] === now) continue;
    memo.done[state] = now;
    const n = state >> 2;
    const d: Dir = DIRS[state & 3] ?? 0;
    const here = costOf(state);
    const f = goal.get(n);
    // A finish is reached from any way but out of its box; the turn into the stub is a bend, which
    // the cost to the node counts.
    if (f !== undefined && d !== OUT[f.side]) {
      const nodes: number[] = [];
      let s = state;
      let first = state;
      while (s >= 0) {
        nodes.push(s >> 2);
        first = s;
        s = memo.back[s] ?? -1;
      }
      const start = starts[memo.origin[first] ?? -1];
      return start ? { start, finish: f, nodes: nodes.reverse() } : undefined;
    }
    const i = n % nx;
    const j = Math.floor(n / nx);
    for (const nd of [0, 1, 2, 3] as const) {
      if (nd === (d + 2) % 4) continue;
      let m: number;
      let edge: number;
      let length: number;
      if (nd === 0) {
        if (i + 1 >= nx) continue;
        m = n + 1;
        edge = n;
        length = (g.xs[i + 1] ?? 0) - (g.xs[i] ?? 0);
      } else if (nd === 2) {
        if (i === 0) continue;
        m = n - 1;
        edge = m;
        length = (g.xs[i] ?? 0) - (g.xs[i - 1] ?? 0);
      } else if (nd === 1) {
        if (j + 1 >= g.ys.length) continue;
        m = n + nx;
        edge = n;
        length = (g.ys[j + 1] ?? 0) - (g.ys[j] ?? 0);
      } else {
        if (j === 0) continue;
        m = n - nx;
        edge = m;
        length = (g.ys[j] ?? 0) - (g.ys[j - 1] ?? 0);
      }
      const along = nd === 0 || nd === 2;
      const free = along ? g.right[edge] : g.down[edge];
      if (!free || !g.node[m]) continue;
      const shared = (along ? use.right[edge] : use.down[edge]) ?? 0;
      // A stretch of a route this one crossed or hid before: running along it does again.
      const again = avoid !== undefined && ((avoid[edge] ?? 0) & (along ? 1 : 2)) !== 0;
      // Running into a node that a placed route passes the other way crosses it; so does going
      // straight on from a stub through a route that passes its end.
      const fromStub = memo.back[state] === -1 && nd === d;
      const across =
        ((along ? use.v[m] : use.h[m]) ?? 0) +
        (fromStub ? ((along ? use.v[n] : use.h[n]) ?? 0) : 0);
      // A line full of routes has no room for one more: it would hide one, as bad as a crossing.
      const full = room !== undefined && shared > 0 && shared >= room(edge, along);
      const c =
        here +
        length +
        (nd === d ? 0 : BEND) +
        (room !== undefined ? SHARE * shared : 0) +
        (full || again ? CROSS : across > 0 ? (room !== undefined ? CROSS : SKETCH_CROSS) : 0) +
        (goal.get(m)?.extra ?? 0) +
        (goal.has(m) && nd !== (OUT[goal.get(m)?.side ?? "left"] + 2) % 4 ? BEND : 0);
      const next = m * 4 + nd;
      if (c < costOf(next)) {
        memo.cost[next] = c;
        memo.stamp[next] = now;
        memo.back[next] = state;
        heap.push(c + h(m) * TIE, next);
      }
    }
  }
  return undefined;
}

// The pairs of routes that cross, or that run along one line so close that one hides the other.
function clashesOf(routes: readonly Pt[][]): [number, number][] {
  type Seg = { r: number; k: 0 | 1; at: number; lo: number; hi: number };
  const segs: Seg[] = [];
  routes.forEach((pts, r) => {
    for (let i = 0; i + 1 < pts.length; i++) {
      const a = pts[i];
      const b = pts[i + 1];
      if (!a || !b) continue;
      // k is the axis that stays the same along the segment.
      const k = a[0] === b[0] ? 0 : 1;
      const o = k === 0 ? 1 : 0;
      segs.push({ r, k, at: a[k], lo: Math.min(a[o], b[o]), hi: Math.max(a[o], b[o]) });
    }
  });
  const out = new Map<string, [number, number]>();
  segs.forEach((a, x) =>
    segs.slice(x + 1).forEach((b) => {
      if (a.r === b.r) return;
      const clash =
        a.k === b.k
          ? Math.abs(a.at - b.at) < TRACK - 2 && Math.min(a.hi, b.hi) - Math.max(a.lo, b.lo) > TRACK
          : a.lo + 1 < b.at && b.at < a.hi - 1 && b.lo + 1 < a.at && a.at < b.hi - 1;
      const pair: [number, number] = [Math.min(a.r, b.r), Math.max(a.r, b.r)];
      if (clash) out.set(pair.join(" "), pair);
    }),
  );
  return [...out.values()];
}

// Drops the points that add nothing: repeats, and points in the middle of a straight run.
function simplify(pts: readonly Pt[]): Pt[] {
  const out: Pt[] = [];
  for (const p of pts) {
    const last = out[out.length - 1];
    if (last && Math.abs(last[0] - p[0]) < 0.01 && Math.abs(last[1] - p[1]) < 0.01) continue;
    const before = out[out.length - 2];
    if (
      before &&
      last &&
      ((Math.abs(before[0] - last[0]) < 0.01 && Math.abs(last[0] - p[0]) < 0.01) ||
        (Math.abs(before[1] - last[1]) < 0.01 && Math.abs(last[1] - p[1]) < 0.01))
    )
      out[out.length - 1] = p;
    else out.push(p);
  }
  return out;
}

const lengthOf = (pts: readonly Pt[]): number =>
  pts.reduce((s, p, i) => {
    const prev = pts[i - 1];
    return prev ? s + dist(prev, p) : s;
  }, 0);

// The point at a share t of the way along a route.
function at(pts: readonly Pt[], t: number): Pt {
  let left = lengthOf(pts) * t;
  for (let i = 1; i < pts.length; i++) {
    const a = pts[i - 1];
    const b = pts[i];
    if (!a || !b) continue;
    const d = dist(a, b);
    if (left <= d && d > 0)
      return [a[0] + ((b[0] - a[0]) * left) / d, a[1] + ((b[1] - a[1]) * left) / d];
    left -= d;
  }
  return pts[pts.length - 1] ?? [0, 0];
}

// The SVG path of a route, with each corner rounded.
function pathOf(pts: readonly Pt[]): string {
  const first = pts[0];
  if (!first) return "";
  let d = `M${fmt(first)}`;
  for (let i = 1; i < pts.length - 1; i++) {
    const a = pts[i - 1];
    const c = pts[i];
    const b = pts[i + 1];
    if (!a || !c || !b) continue;
    const r = Math.min(CORNER, dist(a, c) / 2, dist(c, b) / 2);
    const inA = dist(a, c) || 1;
    const outB = dist(c, b) || 1;
    const p1: Pt = [c[0] + ((a[0] - c[0]) * r) / inA, c[1] + ((a[1] - c[1]) * r) / inA];
    const p2: Pt = [c[0] + ((b[0] - c[0]) * r) / outB, c[1] + ((b[1] - c[1]) * r) / outB];
    d += ` L${fmt(p1)} Q${fmt(c)} ${fmt(p2)}`;
  }
  const last = pts[pts.length - 1];
  if (last && pts.length > 1) d += ` L${fmt(last)}`;
  return d;
}

// A run of a route between two bends: the segment from point i to point i + 1. pos is where it
// lies across its axis; lo and hi are where it starts and ends along it; min and max bound where
// it may move.
type Run = {
  readonly route: number;
  readonly i: number;
  readonly pos: number;
  readonly lo: number;
  readonly hi: number;
  readonly min: number;
  readonly max: number;
};

// A walk along a route: its points, the point it is at, and the way through the points.
type Walk = { readonly pts: readonly Pt[]; c: number; readonly step: number };

const cross = (u: Pt, w: Pt): number => u[0] * w[1] - u[1] * w[0];
const unit = (p: Pt, q: Pt): Pt => [Math.sign(q[0] - p[0]), Math.sign(q[1] - p[1])];

// Walks two routes that share their path, both heading the way v, until they part: 1 when a then
// lies on the side of b that a positive cross with v points to, -1 on the other, 0 when they
// part nowhere. Where the two part, the one that turns toward a side lies on that side; turning
// together keeps the sides.
function parting(wa: Walk, wb: Walk, way: Pt): number {
  let v = way;
  for (let guard = 0; guard < 64; guard++) {
    const pa = wa.pts[wa.c];
    const pb = wb.pts[wb.c];
    if (!pa || !pb) return 0;
    const da = pa[0] * v[0] + pa[1] * v[1];
    const db = pb[0] * v[0] + pb[1] * v[1];
    const na = wa.pts[wa.c + wa.step];
    const nb = wb.pts[wb.c + wb.step];
    if (da < db - 0.5) {
      // a turns first, and b goes on.
      return na ? Math.sign(cross(v, unit(pa, na))) : 0;
    }
    if (db < da - 0.5) return nb ? -Math.sign(cross(v, unit(pb, nb))) : 0;
    if (!na || !nb) return 0;
    const ua = unit(pa, na);
    const ub = unit(pb, nb);
    if (ua[0] !== ub[0] || ua[1] !== ub[1]) return Math.sign(cross(v, ua) - cross(v, ub));
    v = ua;
    wa.c += wa.step;
    wb.c += wb.step;
  }
  return 0;
}

// Where a run lies against another on their line, by walking along both routes from the run, one
// way along the line: 1 when a lies on the larger side across the line (k), -1 on the smaller, 0
// when they part nowhere.
function sideOf(a: Run, b: Run, routes: readonly Pt[][], k: 0 | 1, up: boolean): number {
  const o = k === 0 ? 1 : 0;
  const start = (g: Run): Walk => {
    const pts = routes[g.route] ?? [];
    const first = pts[g.i]?.[o] ?? 0;
    const second = pts[g.i + 1]?.[o] ?? 0;
    // The end of the run that lies the way of the walk, and the way through the points from it.
    const towardSecond = up ? second > first : second < first;
    return towardSecond ? { pts, c: g.i + 1, step: 1 } : { pts, c: g.i, step: -1 };
  };
  const way: Pt = o === 0 ? [up ? 1 : -1, 0] : [0, up ? 1 : -1];
  const across: Pt = k === 0 ? [1, 0] : [0, 1];
  return parting(start(a), start(b), way) * Math.sign(cross(way, across));
}

// Orders the runs on one line from the smaller to the larger side across it.
// Routes that never part run side by side from box to box: travelling between their boxes one
// fixed way, from the box whose name sorts first, the earlier route keeps to the side that a
// positive cross with that way points to, so the two never swap places.
function ordered(
  group: readonly Run[],
  routes: readonly Pt[][],
  k: 0 | 1,
  forward: readonly boolean[],
): Run[] {
  const across: Pt = k === 0 ? [1, 0] : [0, 1];
  const tie = (a: Run, b: Run): number => {
    const pts = routes[a.route] ?? [];
    const p = pts[a.i];
    const q = pts[a.i + 1];
    if (!p || !q) return a.route - b.route;
    const way = unit(p, q);
    const dir: Pt = forward[a.route] ? way : [-way[0], -way[1]];
    const larger = cross(dir, across) > 0;
    return (a.route < b.route ? 1 : -1) * (larger ? 1 : -1);
  };
  const compare = (a: Run, b: Run): number =>
    sideOf(a, b, routes, k, false) || sideOf(a, b, routes, k, true) || tie(a, b);
  const out: Run[] = [];
  for (const g of group) {
    let n = out.length;
    for (let prev = out[n - 1]; prev !== undefined && compare(g, prev) < 0; prev = out[n - 1]) n--;
    out.splice(n, 0, g);
  }
  return out;
}

// Moves apart the runs that lie on one line, so no arrow hides another. The runs into and out of
// the boxes keep their places on the sides, which are apart already. A run between two bends
// moves across, within the room that its neighbours and the boxes leave it, in the order that
// lets each route leave the line toward its own side. The orders come from the routes as the
// search left them, so the moves on one line agree with those on the others.
function separate(
  routes: Pt[][],
  boxes: readonly Rect[],
  lead: number,
  forward: readonly boolean[],
): void {
  const snapshot = routes.map((pts) => pts.slice());
  const moves: { route: number; i: number; k: 0 | 1; v: number }[] = [];
  for (const k of [0, 1] as const) {
    // k is the axis across the run: 0 for runs along y, 1 for runs along x.
    const o = k === 0 ? 1 : 0;
    const runs: Run[] = [];
    snapshot.forEach((pts, r) => {
      for (let i = 1; i < pts.length - 2; i++) {
        const a = pts[i];
        const b = pts[i + 1];
        const before = pts[i - 1];
        const after = pts[i + 2];
        if (!a || !b || !before || !after || a[k] !== b[k] || a[o] === b[o]) continue;
        const lo = Math.min(a[o], b[o]);
        const hi = Math.max(a[o], b[o]);
        let min = -Infinity;
        let max = Infinity;
        // The run may not pass the far end of a neighbour; next to a box, it keeps a stub.
        for (const [e, port] of [
          [before[k], i - 1 === 0],
          [after[k], i + 2 === pts.length - 1],
        ] as const) {
          const keep = port ? Math.max(lead * 0.6, CLEAR + 1) : TRACK / 2;
          if (e < a[k]) min = Math.max(min, e + keep);
          else max = Math.min(max, e - keep);
        }
        for (const box of boxes) {
          const b0 = k === 0 ? box.y : box.x;
          const b1 = k === 0 ? box.y + box.height : box.x + box.width;
          if (b1 + CLEAR <= lo || b0 - CLEAR >= hi) continue;
          const c0 = (k === 0 ? box.x : box.y) - CLEAR;
          const c1 = (k === 0 ? box.x + box.width : box.y + box.height) + CLEAR;
          if (c1 <= a[k]) min = Math.max(min, c1);
          else if (c0 >= a[k]) max = Math.min(max, c0);
        }
        runs.push({ route: r, i, pos: a[k], lo, hi, min, max });
      }
    });
    // Groups of runs of different routes that lie on one line and overlap.
    const parent = runs.map((_, i) => i);
    const find = (i: number): number => {
      let r = i;
      while (parent[r] !== r) r = parent[r] ?? r;
      return r;
    };
    runs.forEach((a, i) =>
      runs.slice(i + 1).forEach((b, j) => {
        if (a.route === b.route) return;
        if (Math.abs(a.pos - b.pos) >= TRACK - 0.5) return;
        if (a.hi <= b.lo - TRACK || b.hi <= a.lo - TRACK) return;
        parent[find(i + 1 + j)] = find(i);
      }),
    );
    const groups = new Map<number, Run[]>();
    runs.forEach((run, i) => groups.set(find(i), [...(groups.get(find(i)) ?? []), run]));
    for (const group of groups.values()) {
      if (group.length < 2) continue;
      // The runs side by side, TRACK apart, around their middle, within the room they share.
      const middle = group.reduce((s, g) => s + g.pos, 0) / group.length;
      const lo = Math.max(...group.map((g) => g.min));
      const hi = Math.min(...group.map((g) => g.max));
      const span = (group.length - 1) * TRACK;
      const gap = hi - lo >= span ? TRACK : Math.max(1, (hi - lo) / (group.length - 1));
      const first =
        hi - lo >= span
          ? Math.max(lo, Math.min(hi - span, middle - span / 2))
          : Number.isFinite(lo)
            ? lo
            : middle - span / 2;
      ordered(group, snapshot, k, forward).forEach((g, n) => {
        const want = first + n * gap;
        moves.push({ route: g.route, i: g.i, k, v: Math.max(g.min, Math.min(g.max, want)) });
      });
    }
  }
  for (const { route, i, k, v } of moves) {
    const pts = routes[route];
    if (!pts) continue;
    for (const idx of [i, i + 1]) {
      const p = pts[idx];
      if (p) pts[idx] = k === 0 ? [v, p[1]] : [p[0], v];
    }
  }
}

/** Routes the arrows between the boxes of a layout. */
export function routeArrows(
  arrows: readonly Arrow[],
  layout: Layout,
  options: RouteOptions = {},
): RoutedArrow[] {
  const lead = options.lead ?? LEAD;
  const label = options.label ?? LABEL;
  const blocks = [...layout.boxes.values(), ...(options.obstacles ?? [])];
  const specs = arrows.flatMap((arrow) => {
    const p = layout.boxes.get(arrow.from);
    const q = layout.boxes.get(arrow.to);
    return p && q ? [{ arrow, p, q }] : [];
  });
  if (specs.length === 0) return [];

  // Shortest first, so the short arrows get the most direct routes; loops last, so each takes
  // the side that the other arrows leave freest.
  const order = specs
    .map(
      (s, i) =>
        [s.arrow.from === s.arrow.to ? Infinity : dist(centre(s.p), centre(s.q)), i] as const,
    )
    .sort(([m, i], [n, j]) => m - n || i - j)
    .map(([, i]) => i);
  const margin = 4 * lead + 40;
  const frameXs = [
    Math.min(...blocks.map((b) => b.x)) - margin,
    Math.max(...blocks.map((b) => b.x + b.width)) + margin,
  ];
  const frameYs = [
    Math.min(...blocks.map((b) => b.y)) - margin,
    Math.max(...blocks.map((b) => b.y + b.height)) + margin,
  ];
  const endOf = (b: Rect, side: Side, slot: number, extra = 0): End => {
    const port = portAt(b, side, slot);
    return { side, slot, port, stub: stubOf(port, side, lead), extra };
  };

  // A router on a grid of lines around every box and through the given places on the sides.
  const routerOf = (slotXs: readonly number[], slotYs: readonly number[], careful: boolean) => {
    const xs: number[] = [...frameXs];
    const ys: number[] = [...frameYs];
    for (const b of blocks) {
      xs.push(b.x - lead, b.x + b.width + lead);
      ys.push(b.y - lead, b.y + b.height + lead);
    }
    const grid = gridOf(blocks, linesOf(slotXs, xs), linesOf(slotYs, ys));
    const nx = grid.xs.length;
    const size = nx * grid.ys.length;
    const memo = memoOf(size);
    const use: Use = {
      h: new Uint16Array(size),
      v: new Uint16Array(size),
      right: new Uint16Array(size),
      down: new Uint16Array(size),
    };
    // How many routes can run side by side on a stretch of the grid: the room between the boxes
    // on either side of it, one TRACK for each.
    const rooms = new Map<number, number>();
    const room = (edge: number, along: boolean): number => {
      const id = edge * 2 + (along ? 0 : 1);
      const known = rooms.get(id);
      if (known !== undefined) return known;
      const i = edge % nx;
      const j = Math.floor(edge / nx);
      // Along x: the stretch from (x0, line) to (x1, line); along y: from (line, x0) to (line, x1).
      const line = along ? (grid.ys[j] ?? 0) : (grid.xs[i] ?? 0);
      const x0 = along ? (grid.xs[i] ?? 0) : (grid.ys[j] ?? 0);
      const x1 = along ? (grid.xs[i + 1] ?? 0) : (grid.ys[j + 1] ?? 0);
      let lo = -Infinity;
      let hi = Infinity;
      for (const b of blocks) {
        const s0 = (along ? b.x : b.y) - CLEAR;
        const s1 = (along ? b.x + b.width : b.y + b.height) + CLEAR;
        if (s1 <= x0 || s0 >= x1) continue;
        const c0 = (along ? b.y : b.x) - CLEAR;
        const c1 = (along ? b.y + b.height : b.x + b.width) + CLEAR;
        if (c1 <= line) lo = Math.max(lo, c1);
        else if (c0 >= line) hi = Math.min(hi, c0);
      }
      const n = Number.isFinite(hi - lo) ? Math.max(1, Math.floor((hi - lo) / TRACK) + 1) : 1000;
      rooms.set(id, n);
      return n;
    };
    const flat = (a: number, b: number): boolean => Math.abs(a - b) === 1;
    const sideways = (side: Side): boolean => side === "left" || side === "right";
    // Marks a route as placed, or with -1 takes it away. Each stretch of the grid it runs along
    // is shared. Each node it passes straight through is crossed by a route that passes it the
    // other way; a node where it turns is not, since a route through it can always be nudged
    // around the corner. With stubs, a route runs into its first and last node from the side of
    // its box.
    const mark = (found: Found, by: 1 | -1): void => {
      const nodes = found.nodes;
      for (let n = 0; n + 1 < nodes.length; n++) {
        const a = nodes[n] ?? 0;
        const b = nodes[n + 1] ?? 0;
        const lo = Math.min(a, b);
        if (flat(a, b)) use.right[lo] = (use.right[lo] ?? 0) + by;
        else use.down[lo] = (use.down[lo] ?? 0) + by;
      }
      for (let n = 0; n < nodes.length; n++) {
        const m = nodes[n] ?? 0;
        const before =
          n > 0 ? flat(nodes[n - 1] ?? 0, m) : found.stubs ? sideways(found.start.side) : undefined;
        const after =
          n + 1 < nodes.length
            ? flat(m, nodes[n + 1] ?? 0)
            : found.stubs
              ? sideways(found.finish.side)
              : undefined;
        if (before === undefined || after === undefined || before !== after) continue;
        if (before) use.h[m] = (use.h[m] ?? 0) + by;
        else use.v[m] = (use.v[m] ?? 0) + by;
      }
    };
    return {
      // Routes from one of the starts to one of the finishes, and marks the route as placed.
      route: (
        starts: readonly End[],
        finishes: readonly End[],
        stubs: boolean,
        avoid?: Uint8Array,
      ): Found | undefined => {
        const found = search(grid, memo, use, careful ? room : undefined, starts, finishes, avoid);
        if (!found) return undefined;
        const nodes = found.nodes;
        const placed: Found = {
          start: found.start,
          finish: found.finish,
          nodes,
          stubs,
          pts: simplify([
            found.start.port,
            ...nodes.map((n): Pt => [grid.xs[n % nx] ?? 0, grid.ys[Math.floor(n / nx)] ?? 0]),
            found.finish.port,
          ]),
        };
        mark(placed, 1);
        return placed;
      },
      mark,
      // The stretches of the grid that the given routes run along.
      avoid: (founds: readonly Found[]): Uint8Array => {
        const out = new Uint8Array(size);
        for (const f of founds)
          for (let n = 0; n + 1 < f.nodes.length; n++) {
            const a = f.nodes[n] ?? 0;
            const b = f.nodes[n + 1] ?? 0;
            const lo = Math.min(a, b);
            out[lo] = (out[lo] ?? 0) | (flat(a, b) ? 1 : 2);
          }
        return out;
      },
    };
  };

  // A box linked to itself: a loop off one side, between two places along it.
  const loopOf = (b: Rect, side: Side, v0: number, v1: number): Pt[] => {
    const [o, d] = [portAt(b, side, v0), STEP[OUT[side]] ?? [1, 0]];
    const q = portAt(b, side, v1);
    const far = (p: Pt): Pt => [p[0] + d[0] * 2 * lead, p[1] + d[1] * 2 * lead];
    return [o, far(o), far(q), q];
  };
  // The side a loop leaves from: of the sides with room for the loop, where no other box lies
  // within two leads and a clearance of it, the one with the fewest ends so far.
  const loopSideOf = (box: string, b: Rect): Side => {
    const depth = 2 * lead + CLEAR;
    const free = (side: Side): boolean => {
      const r =
        side === "right"
          ? { x: b.x + b.width, y: b.y, width: depth, height: b.height }
          : side === "left"
            ? { x: b.x - depth, y: b.y, width: depth, height: b.height }
            : side === "bottom"
              ? { x: b.x, y: b.y + b.height, width: b.width, height: depth }
              : { x: b.x, y: b.y - depth, width: b.width, height: depth };
      return !blocks.some(
        (o) =>
          o !== b &&
          o.x < r.x + r.width &&
          r.x < o.x + o.width &&
          o.y < r.y + r.height &&
          r.y < o.y + o.height,
      );
    };
    const fits = (side: Side): boolean =>
      (load.get(sideKey(box, side)) ?? 0) + 2 <= slotsOf(b, side).length;
    const all = (["right", "bottom", "left", "top"] as const).filter(free);
    const roomy = all.some(fits) ? all.filter(fits) : all;
    const ends = (side: Side): number => load.get(sideKey(box, side)) ?? 0;
    return (
      roomy.reduce<Side | undefined>(
        (best, side) => (best === undefined || ends(side) < ends(best) ? side : best),
        undefined,
      ) ?? "right"
    );
  };
  const self = (i: number): boolean => specs[i]?.arrow.from === specs[i]?.arrow.to;

  // First, every end at the middle of its side, to learn which side each arrow uses and where it
  // goes from there. A side that holds as many ends as it has places is full.
  const middles = specs.flatMap((s) => [s.p, s.q]);
  const first = routerOf(
    middles.map((b) => b.x + b.width / 2),
    middles.map((b) => b.y + b.height / 2),
    false,
  );
  const load = new Map<string, number>();
  const sideKey = (box: string, side: Side): string => `${box}\u0000${side}`;
  // A full side takes no more ends, so ends never sit closer than a head is wide; only when
  // every side is full does one take more, at a cost.
  const middleEnds = (box: string, b: Rect): End[] => {
    const ends = SIDES.map((side) => {
      const full = (load.get(sideKey(box, side)) ?? 0) >= slotsOf(b, side).length;
      return { full, end: endOf(b, side, slotsOf(b, side)[0] ?? 0, full ? CROSS : 0) };
    });
    const open = ends.filter((e) => !e.full);
    return (open.length > 0 ? open : ends).map((e) => e.end);
  };
  const sketch: Pt[][] = specs.map(() => []);
  const sidesOf: [Side, Side][] = specs.map(() => ["right", "left"]);
  for (const idx of order) {
    const s = specs[idx];
    if (!s) continue;
    if (self(idx)) {
      const side = loopSideOf(s.arrow.from, s.p);
      const mid = slotsOf(s.p, side)[0] ?? 0;
      sketch[idx] = loopOf(s.p, side, mid, mid + SLOT);
      sidesOf[idx] = [side, side];
    } else {
      const found = first.route(middleEnds(s.arrow.from, s.p), middleEnds(s.arrow.to, s.q), false);
      if (!found) continue;
      sketch[idx] = found.pts;
      sidesOf[idx] = [found.start.side, found.finish.side];
    }
    for (const [box, side] of [
      [s.arrow.from, sidesOf[idx]?.[0] ?? "right"],
      [s.arrow.to, sidesOf[idx]?.[1] ?? "left"],
    ] as const)
      load.set(sideKey(box, side), (load.get(sideKey(box, side)) ?? 0) + 1);
  }

  // Then the places on each side: the ends spread around the middle, in the order in which their
  // routes part from each other, so that none crosses another as it leaves the side.
  type Tip = { readonly idx: number; readonly end: 0 | 1 };
  const groups = new Map<string, Tip[]>();
  specs.forEach((s, idx) => {
    for (const end of [0, 1] as const) {
      const box = end === 0 ? s.arrow.from : s.arrow.to;
      const k = sideKey(box, sidesOf[idx]?.[end] ?? "right");
      groups.set(k, [...(groups.get(k) ?? []), { idx, end }]);
    }
  });
  const places = specs.map((): [number, number] => [0, 0]);
  // The places taken on each side, so a fallback end never sits on another.
  const usedSlots = new Map<string, Set<number>>();
  const take = (key: string, v: number): void => {
    const set = usedSlots.get(key) ?? new Set<number>();
    set.add(round(v));
    usedSlots.set(key, set);
  };
  const slotXs: number[] = [];
  const slotYs: number[] = [];
  for (const list of groups.values()) {
    const g0 = list[0];
    if (!g0) continue;
    const s0 = specs[g0.idx];
    const side = sidesOf[g0.idx]?.[g0.end] ?? "right";
    const b = g0.end === 0 ? s0?.p : s0?.q;
    if (!b) continue;
    const out = STEP[OUT[side]] ?? [1, 0];
    const vertical = side === "left" || side === "right";
    const along: Pt = vertical ? [0, 1] : [1, 0];
    const flip = Math.sign(cross(out, along));
    const walk = (g: Tip): Walk => {
      const pts = sketch[g.idx] ?? [];
      return g.end === 0 ? { pts, c: 0, step: 1 } : { pts, c: pts.length - 1, step: -1 };
    };
    // Ends whose routes never part: see ordered.
    const here = (g: Tip): string =>
      (g.end === 0 ? specs[g.idx]?.arrow.from : specs[g.idx]?.arrow.to) ?? "";
    const far = (g: Tip): string =>
      (g.end === 0 ? specs[g.idx]?.arrow.to : specs[g.idx]?.arrow.from) ?? "";
    const tie = (a: Tip, c: Tip): number =>
      (a.idx < c.idx ? 1 : -1) * (here(a) <= far(a) ? 1 : -1) * flip;
    const compare = (a: Tip, c: Tip): number =>
      parting(walk(a), walk(c), out) * flip || (a.idx === c.idx ? a.end - c.end : tie(a, c));
    const tips: Tip[] = [];
    for (const g of list) {
      let n = tips.length;
      for (let prev = tips[n - 1]; prev !== undefined && compare(g, prev) < 0; prev = tips[n - 1])
        n--;
      tips.splice(n, 0, g);
    }
    const slots = slotsOf(b, side);
    const mid = slots[0] ?? 0;
    const n = tips.length;
    const length = vertical ? b.height : b.width;
    const gap = n <= slots.length ? SLOT : Math.max(1, (length - 2) / (n + 1));
    const low = Math.floor(n / 2);
    tips.forEach((g, m) => {
      const v = round(mid + (m - low) * gap);
      const pl = places[g.idx];
      if (pl) pl[g.end] = v;
      take(sideKey(g0.end === 0 ? (s0?.arrow.from ?? "") : (s0?.arrow.to ?? ""), side), v);
      (vertical ? slotYs : slotXs).push(v);
    });
  }

  // Last, each arrow from its place to its place, on a grid through those places.
  const final = routerOf(slotXs, slotYs, true);
  const raw: Pt[][] = specs.map(() => []);
  const placed: (Found | undefined)[] = specs.map(() => undefined);
  for (const idx of order) {
    const s = specs[idx];
    const pl = places[idx];
    const sides = sidesOf[idx];
    if (!s || !pl || !sides) continue;
    if (self(idx)) {
      // A loop off its side, between its two places, kept clear of the boxes around.
      const loop = final.route([endOf(s.p, sides[0], pl[0])], [endOf(s.p, sides[1], pl[1])], true);
      placed[idx] = loop;
      raw[idx] = loop ? loop.pts : loopOf(s.p, sides[0], pl[0], pl[1]);
      continue;
    }
    // When its own places give no route: any free place on any side of each box.
    const freeEnds = (box: string, b: Rect): End[] =>
      SIDES.flatMap((side) =>
        slotsOf(b, side)
          .filter((v) => !usedSlots.get(sideKey(box, side))?.has(round(v)))
          .map((v) => endOf(b, side, v)),
      );
    const found =
      final.route([endOf(s.p, sides[0], pl[0])], [endOf(s.q, sides[1], pl[1])], true) ??
      final.route(freeEnds(s.arrow.from, s.p), freeEnds(s.arrow.to, s.q), true);
    if (found && (found.start.slot !== pl[0] || found.finish.slot !== pl[1])) {
      take(sideKey(s.arrow.from, found.start.side), found.start.slot);
      take(sideKey(s.arrow.to, found.finish.side), found.finish.slot);
    }
    if (found) {
      placed[idx] = found;
      raw[idx] = found.pts;
      continue;
    }
    // No route on the grid: an elbow between the facing sides.
    const P = portAt(s.p, "right", s.p.y + s.p.height / 2);
    const Q = portAt(s.q, "left", s.q.y + s.q.height / 2);
    const m = (P[0] + Q[0]) / 2;
    raw[idx] = simplify([P, [m, P[1]], [m, Q[1]], Q]);
  }

  // The routes spread apart, with their clashes: where two cross, or run so close that one hides
  // the other.
  const forward = specs.map((s) => s.arrow.from <= s.arrow.to);
  const settle = (): { routes: Pt[][]; clashes: [number, number][] } => {
    const routes = raw.map((pts) => pts.slice());
    separate(routes, blocks, lead, forward);
    for (let r = 0; r < routes.length; r++) routes[r] = simplify(routes[r] ?? []);
    return { routes, clashes: clashesOf(routes) };
  };
  // Clashes are mended one pair at a time, while there are few enough to mend: by swapping the
  // places of the two ends that share a side, or by routing one again off the stretches of the
  // grid that the other runs along. A change stays only if it leaves fewer clashes.
  const rank = new Map(order.map((idx, n) => [idx, n]));
  const boxOf = (idx: number, end: 0 | 1): string =>
    (end === 0 ? specs[idx]?.arrow.from : specs[idx]?.arrow.to) ?? "";
  const endsOf = (f: Found): [End, End] => [f.start, f.finish];
  const withSlot = (idx: number, end: 0 | 1, e: End, slot: number): End => {
    const s = specs[idx];
    const b = end === 0 ? s?.p : s?.q;
    return b ? endOf(b, e.side, slot) : e;
  };
  // Takes the routes of the given arrows away and routes them again with the given ends, in
  // turn; returns how to undo it, or undefined if one finds no route.
  const reroute = (
    jobs: readonly { idx: number; ends: [End, End]; avoid?: number[] }[],
  ): (() => void) | undefined => {
    const old = jobs.map((j) => placed[j.idx]);
    for (const f of old) if (f) final.mark(f, -1);
    const made: Found[] = [];
    const undo = (): void => {
      for (const f of made) final.mark(f, -1);
      jobs.forEach((j, n) => {
        const f = old[n];
        if (f) final.mark(f, 1);
        placed[j.idx] = f;
        raw[j.idx] = f ? f.pts : (raw[j.idx] ?? []);
      });
    };
    for (const j of jobs) {
      const avoid = j.avoid
        ? final.avoid(j.avoid.flatMap((i) => (placed[i] ? [placed[i]] : [])))
        : undefined;
      const f = final.route([j.ends[0]], [j.ends[1]], true, avoid);
      if (!f) {
        undo();
        return undefined;
      }
      made.push(f);
      placed[j.idx] = f;
      raw[j.idx] = f.pts;
    }
    return undo;
  };
  const tries = (a: number, b: number): (() => (() => void) | undefined)[] => {
    const fa = placed[a];
    const fb = placed[b];
    if (!fa || !fb) return [];
    const out: (() => (() => void) | undefined)[] = [];
    for (const ea of [0, 1] as const)
      for (const eb of [0, 1] as const) {
        const A = endsOf(fa)[ea];
        const B = endsOf(fb)[eb];
        if (boxOf(a, ea) !== boxOf(b, eb) || A.side !== B.side || self(a) || self(b)) continue;
        out.push(() => {
          const na = endsOf(fa);
          const nb = endsOf(fb);
          na[ea] = withSlot(a, ea, A, B.slot);
          nb[eb] = withSlot(b, eb, B, A.slot);
          const jobs = [
            { idx: a, ends: na },
            { idx: b, ends: nb },
          ];
          return reroute((rank.get(a) ?? 0) < (rank.get(b) ?? 0) ? jobs : jobs.reverse());
        });
      }
    out.push(() => reroute([{ idx: b, ends: endsOf(fb), avoid: [a] }]));
    out.push(() => reroute([{ idx: a, ends: endsOf(fa), avoid: [b] }]));
    return out;
  };
  let settled = settle();
  for (
    let pass = 0;
    pass < 3 && settled.clashes.length > 0 && settled.clashes.length <= 20;
    pass++
  ) {
    let mended = false;
    for (const [a, b] of settled.clashes) {
      for (const attempt of tries(a, b)) {
        const undo = attempt();
        if (!undo) continue;
        const next = settle();
        if (next.clashes.length < settled.clashes.length) {
          settled = next;
          mended = true;
          break;
        }
        undo();
      }
    }
    if (!mended) break;
  }
  const routes = settled.routes;

  // Each label sits on its own route, at the first point along it, middle first, that is clear
  // of every box, of every other route and of the labels already placed.
  const taken: Rect[] = [];
  const touches = (r: Rect, a: Pt, b: Pt): boolean =>
    Math.max(a[0], b[0]) > r.x &&
    Math.min(a[0], b[0]) < r.x + r.width &&
    Math.max(a[1], b[1]) > r.y &&
    Math.min(a[1], b[1]) < r.y + r.height;
  const meets = (r: Rect, o: Rect, pad: number): boolean =>
    r.x < o.x + o.width + pad &&
    r.x + r.width + pad > o.x &&
    r.y < o.y + o.height + pad &&
    r.y + r.height + pad > o.y;
  const clashes = (r: Rect, own: number): number => {
    let n = 0;
    for (const b of blocks) if (meets(r, b, 0)) n += 3;
    for (const o of taken) if (meets(r, o, 2)) n += 2;
    routes.forEach((pts, q) => {
      if (q === own) return;
      for (let i = 1; i < pts.length; i++) {
        const a = pts[i - 1];
        const b = pts[i];
        if (a && b && touches(r, a, b)) {
          n += 2;
          return;
        }
      }
    });
    return n;
  };
  const labels = new Map<number, Pt>();
  const byLength = routes
    .map((pts, i) => [lengthOf(pts), i] as const)
    .sort(([m, i], [n, j]) => m - n || i - j)
    .map(([, i]) => i);
  for (const r of byLength) {
    const pts = routes[r] ?? [];
    const s = specs[r];
    if (!s || pts.length < 2) continue;
    const text = options.labels?.get(s.arrow.name) ?? s.arrow.name;
    const w = textWidth(text, label.font) + label.pad;
    let best: { c: number; pt: Pt; rect: Rect } | undefined;
    for (const t of [0.5, 0.42, 0.58, 0.34, 0.66, 0.26, 0.74, 0.18, 0.82]) {
      const pt = at(pts, t);
      const rect = {
        x: pt[0] - w / 2,
        y: pt[1] - label.height / 2,
        width: w,
        height: label.height,
      };
      const c = clashes(rect, r);
      if (!best || c < best.c) best = { c, pt, rect };
      if (!c) break;
    }
    if (best) {
      taken.push(best.rect);
      labels.set(r, best.pt);
    }
  }

  return specs.flatMap((s, r) => {
    const pts = routes[r] ?? [];
    const tail = pts[pts.length - 1];
    const before = pts[pts.length - 2];
    if (!tail || !before) return [];
    const way: Pt = [tail[0] - before[0], tail[1] - before[1]];
    const into = STEP[(OUT[sidesOf[r]?.[1] ?? "left"] + 2) % 4] ?? [1, 0];
    const dir = Math.hypot(...way) > 1e-6 ? way : into;
    const mid = labels.get(r) ?? at(pts, 0.5);
    return [
      {
        name: s.arrow.name,
        from: s.arrow.from,
        to: s.arrow.to,
        d: pathOf(pts),
        head: {
          x: round(tail[0]),
          y: round(tail[1]),
          angle: round((Math.atan2(dir[1], dir[0]) * 180) / Math.PI),
        },
        label: { x: round(mid[0]), y: round(mid[1]) },
      },
    ];
  });
}
