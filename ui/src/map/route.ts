// The routes of a map's arrows: a port of the router of the ontology's map page (layering.html).
// Each arrow tries pairs of sides of its two boxes and keeps the pair that scores best; ends that
// share a side spread along it; each curve ends with a straight run into the arrowhead; each label
// sits clear of boxes and of other labels. Pure functions: the same input gives the same output.
import type { components } from "../api/schema.gen";
import { BOX, textWidth, type Layout, type Rect } from "./layout";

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

// A label: its font, its padding across, and its height around its middle.
export const LABEL = { font: 11, pad: 10, height: 15 } as const;

type Pt = readonly [number, number];
type Side = "top" | "bottom" | "left" | "right";
// Four points of a cubic Bézier curve, then a straight run to the tail on the border.
type Curve = { readonly c: readonly [Pt, Pt, Pt, Pt]; readonly tail: Pt };
type Pick = { sides: readonly [Side, Side]; k: number; fixed: readonly [number, number] | null };

type Spec = {
  readonly arrow: Arrow;
  readonly p: Rect;
  readonly q: Rect;
  readonly self: boolean;
  readonly labelW: number;
  sides?: readonly [Side, Side];
  k: number;
  f: [number, number] | null;
  fixed: readonly [number, number] | null;
  curve?: Curve;
  pts?: Pt[];
  thin?: Pt[];
  box?: Rect;
};

const SIDES: readonly Side[] = ["top", "bottom", "left", "right"];
const DIR: Readonly<Record<Side, Pt>> = {
  top: [0, -1],
  bottom: [0, 1],
  left: [-1, 0],
  right: [1, 0],
};
// How far each end's control point reaches, as a share of the distance.
const BENDS = [0.4, 0.15, 0.75];
// The curve proper stops this short of the border, so the head sits on a straight stretch.
const STRAIGHT = 14;
const N = 24;
// Past this many arrows, a short arrow tries only the middles of its sides.
const MANY = 40;

const clamp = (v: number, lo: number, hi: number): number => Math.max(lo, Math.min(hi, v));
const centre = (b: Rect): Pt => [b.x + b.width / 2, b.y + b.height / 2];
const dot = (u: Pt, v: Pt): number => u[0] * v[0] + u[1] * v[1];
const dist = (a: Pt, b: Pt): number => Math.hypot(b[0] - a[0], b[1] - a[1]);

// Where on a side ends may sit: on the left and right, within the header line, so the rows
// stay clear.
function span(b: Rect, side: Side): Pt {
  if (side === "left" || side === "right")
    return [b.y + 6, b.y + (b.height > BOX.header + 4 ? BOX.header : b.height) - 6];
  return [b.x + 14, b.x + b.width - 14];
}

function portAt(b: Rect, side: Side, f: number): Pt {
  const [lo, hi] = span(b, side);
  const v = lo + (hi - lo) * f;
  if (side === "left") return [b.x - 1, v];
  if (side === "right") return [b.x + b.width + 1, v];
  return [v, side === "top" ? b.y - 1 : b.y + b.height + 1];
}

// The side of a box that faces another: along whichever axis the gap between them is larger.
function facing(b: Rect, o: Rect): Side {
  const gx = Math.max(o.x - (b.x + b.width), b.x - (o.x + o.width));
  const gy = Math.max(o.y - (b.y + b.height), b.y - (o.y + o.height));
  if (gx >= gy) return centre(o)[0] > centre(b)[0] ? "right" : "left";
  return centre(o)[1] > centre(b)[1] ? "bottom" : "top";
}

function straighten(c: readonly [Pt, Pt, Pt, Pt]): Curve {
  const away: Pt = [c[2][0] - c[3][0], c[2][1] - c[3][1]];
  const len = Math.hypot(...away) || 1;
  const u: Pt = [away[0] / len, away[1] / len];
  return {
    c: [
      c[0],
      c[1],
      [c[2][0] + u[0] * STRAIGHT, c[2][1] + u[1] * STRAIGHT],
      [c[3][0] + u[0] * STRAIGHT, c[3][1] + u[1] * STRAIGHT],
    ],
    tail: c[3],
  };
}

function curveOf(P: Pt, dP: Pt, Q: Pt, dQ: Pt, self: boolean, k = 0.4): Curve {
  // A box linked to itself: a loop off its right side.
  if (self) return straighten([P, [P[0] + 70, P[1] - 26], [Q[0] + 70, Q[1] + 26], Q]);
  const d = clamp(dist(P, Q) * k, 22, 260);
  let d1 = d;
  let d2 = d;
  // Both ends face the same way: reach past the farther one.
  if (dP[0] === dQ[0] && dP[1] === dQ[1]) {
    const off = dot([Q[0] - P[0], Q[1] - P[1]], dP);
    d1 = d * 0.6 + Math.max(0, off);
    d2 = d * 0.6 + Math.max(0, -off);
  }
  return straighten([
    P,
    [P[0] + dP[0] * d1, P[1] + dP[1] * d1],
    [Q[0] + dQ[0] * d2, Q[1] + dQ[1] * d2],
    Q,
  ]);
}

function at(c: readonly [Pt, Pt, Pt, Pt], t: number): Pt {
  const u = 1 - t;
  const v = (k: 0 | 1): number =>
    u * u * u * c[0][k] + 3 * u * u * t * c[1][k] + 3 * u * t * t * c[2][k] + t * t * t * c[3][k];
  return [v(0), v(1)];
}

// Points along a curve, about every 8 units, so no box it passes is missed.
function pointsOf(curve: Curve): Pt[] {
  const c = curve.c;
  const reach = dist(c[0], c[3]) + dist(c[0], c[1]) + dist(c[2], c[3]);
  const n = clamp(Math.ceil(reach / 8), N, 220);
  return Array.from({ length: n + 1 }, (_, i) => at(c, i / n));
}

const inBox = (pt: Pt, b: Rect, m = 2): boolean =>
  pt[0] > b.x + m && pt[0] < b.x + b.width - m && pt[1] > b.y + m && pt[1] < b.y + b.height - m;
const nearBox = (pt: Pt, b: Rect, m: number): boolean =>
  pt[0] > b.x - m && pt[0] < b.x + b.width + m && pt[1] > b.y - m && pt[1] < b.y + b.height + m;

function crossAt(a: Pt, b: Pt, c: Pt, d: Pt): Pt | null {
  const den = (b[0] - a[0]) * (d[1] - c[1]) - (b[1] - a[1]) * (d[0] - c[0]);
  if (!den) return null;
  const t = ((c[0] - a[0]) * (d[1] - c[1]) - (c[1] - a[1]) * (d[0] - c[0])) / den;
  const u = ((c[0] - a[0]) * (b[1] - a[1]) - (c[1] - a[1]) * (b[0] - a[0])) / den;
  return t > 0 && t < 1 && u > 0 && u < 1
    ? [a[0] + t * (b[0] - a[0]), a[1] + t * (b[1] - a[1])]
    : null;
}

const thin = (pts: Pt[]): Pt[] =>
  pts.length <= 40
    ? pts
    : pts.filter((_, i) => i % Math.ceil(pts.length / 40) === 0 || i === pts.length - 1);

function boundsOf(pts: readonly Pt[]): Rect {
  const xs = pts.map((p) => p[0]);
  const ys = pts.map((p) => p[1]);
  const x = Math.min(...xs);
  const y = Math.min(...ys);
  return { x, y, width: Math.max(...xs) - x, height: Math.max(...ys) - y };
}

const overlaps = (a: Rect, b: Rect): boolean =>
  a.x <= b.x + b.width && b.x <= a.x + a.width && a.y <= b.y + b.height && b.y <= a.y + a.height;

const lengthOf = (pts: readonly Pt[]): number =>
  pts.reduce((s, p, i) => {
    const prev = pts[i - 1];
    return prev ? s + dist(prev, p) : s;
  }, 0);

const round = (v: number): number => Math.round(v * 100) / 100;
const fmt = (p: Pt): string => `${round(p[0])},${round(p[1])}`;

export function routeArrows(arrows: readonly Arrow[], layout: Layout): RoutedArrow[] {
  const solid = [...layout.boxes.values()];
  const specs: Spec[] = arrows.flatMap((arrow) => {
    const p = layout.boxes.get(arrow.from);
    const q = layout.boxes.get(arrow.to);
    if (!p || !q) return [];
    return [
      {
        arrow,
        p,
        q,
        self: arrow.from === arrow.to,
        labelW: textWidth(arrow.name, LABEL.font) + LABEL.pad,
        k: 0.4,
        f: null,
        fixed: null,
      },
    ];
  });

  // Ends placed on each side of each box, to keep sides from crowding.
  const load = new Map<string, number>();
  const loadKey = (box: string, side: Side): string => `${box}\u0000${side}`;
  // How many ends a side holds before it is crowded: one per 9 units of where ends may sit.
  const capacity = (b: Rect, side: Side): number => {
    const [lo, hi] = span(b, side);
    return Math.max(1, Math.floor((hi - lo) / 9));
  };

  // Crossings with arrows already placed, except near the boxes at either end, where arrows meet
  // anyway.
  const crossings = (pts: Pt[], box: Rect, ends: readonly Rect[], self: Spec): number => {
    let n = 0;
    const mine = thin(pts);
    for (const o of specs) {
      if (o === self || !o.thin || !o.box || !overlaps(box, o.box)) continue;
      const theirs = o.thin;
      for (let i = 0; i < mine.length - 1; i++)
        for (let j = 0; j < theirs.length - 1; j++) {
          const a = mine[i];
          const b = mine[i + 1];
          const c = theirs[j];
          const d = theirs[j + 1];
          if (!a || !b || !c || !d) continue;
          const x = crossAt(a, b, c, d);
          if (x && ![...ends, o.p, o.q].some((e) => nearBox(x, e, 14))) n++;
        }
    }
    return n;
  };

  // A candidate's cost. Passing over other boxes costs most, then running back over its own
  // boxes, crossing a placed arrow, its length, leaving a box away from the other box, and a busy
  // side. `bound` is the best so far: a candidate whose cheap parts exceed it is dropped early.
  const scoreOf = (
    s: Spec,
    curve: Curve,
    sides: readonly [Side, Side],
    bound = Infinity,
    extra = 0,
  ): number => {
    const ends = s.self ? [s.p] : [s.p, s.q];
    const P = curve.c[0];
    const Q = curve.tail;
    let away = 0;
    let busy = 0;
    let crowd = 0;
    if (!s.self) {
      // Each end should use the side facing the other box, except for two boxes sharing a
      // column (or a row) whose arrow swings out of the same side of both.
      const { p: fa, q: fb } = s;
      const sharedX = fa.x < fb.x + fb.width && fb.x < fa.x + fa.width;
      const sharedY = fa.y < fb.y + fb.height && fb.y < fa.y + fa.height;
      const swing =
        sides[0] === sides[1] &&
        ((sharedX && (sides[0] === "left" || sides[0] === "right")) ||
          (sharedY && (sides[0] === "top" || sides[0] === "bottom")));
      if (!swing) {
        if (sides[0] !== facing(s.p, s.q)) away++;
        if (sides[1] !== facing(s.q, s.p)) away++;
      }
    }
    for (const [b, name, side, end] of [
      [s.p, s.arrow.from, sides[0], 0],
      [s.q, s.arrow.to, sides[1], 1],
    ] as const) {
      const n = (load.get(loadKey(name, side)) ?? 0) - (s.sides && s.sides[end] === side ? 1 : 0);
      busy += n;
      crowd += Math.max(0, n + 1 - capacity(b, side));
    }
    const chord = dist(P, Q) * 1.5;
    const cheap = chord + away * 1500 + busy * 45 + crowd * 700 + extra;
    if (cheap >= bound) return Infinity;
    const pts = pointsOf(curve);
    const box = boundsOf([...curve.c, curve.tail]);
    const near = solid.filter(
      (b) =>
        b.x < box.x + box.width &&
        b.x + b.width > box.x &&
        b.y < box.y + box.height &&
        b.y + b.height > box.y,
    );
    let back = 0;
    const hit = new Map<Rect, number>();
    const skip = Math.max(3, Math.round(pts.length * 0.04));
    for (let i = 1; i < pts.length - 1; i++) {
      const pt = pts[i];
      if (!pt) continue;
      for (const b of near) {
        if (!inBox(pt, b)) continue;
        if (ends.includes(b)) {
          if (i > skip && i < pts.length - 1 - skip) back++;
        } else hit.set(b, (hit.get(b) ?? 0) + 1);
      }
    }
    const over = [...hit.values()].filter((n) => n >= 2).length;
    back = back > 1 ? back : 0;
    const partial = cheap - chord + lengthOf(pts) * 1.5 + over * 500 + back * 1200;
    if (partial >= bound) return Infinity;
    return partial + crossings(pts, boundsOf(pts), ends, s) * 800;
  };

  const geometry = (s: Spec, sides: readonly [Side, Side], fa = 0.5, fb = 0.5, k = 0.4): Curve =>
    curveOf(
      portAt(s.p, sides[0], fa),
      DIR[sides[0]],
      portAt(s.q, sides[1], fb),
      DIR[sides[1]],
      s.self,
      k,
    );

  const setCurve = (s: Spec, curve: Curve): void => {
    s.curve = curve;
    s.pts = pointsOf(curve);
    s.thin = thin(s.pts);
    s.box = boundsOf(s.pts);
  };

  const place = (s: Spec, { sides, k, fixed }: Pick): void => {
    if (s.sides) {
      const a = loadKey(s.arrow.from, s.sides[0]);
      load.set(a, (load.get(a) ?? 1) - 1);
      const b = loadKey(s.arrow.to, s.sides[1]);
      load.set(b, (load.get(b) ?? 1) - 1);
    }
    if (!s.sides || s.sides[0] !== sides[0] || s.sides[1] !== sides[1]) s.f = null;
    // Ends placed off the middle on purpose are not spread.
    s.fixed = fixed;
    if (fixed) s.f = [fixed[0], fixed[1]];
    const f = s.f ?? [0.5, 0.5];
    s.sides = sides;
    s.k = k;
    setCurve(s, geometry(s, sides, f[0], f[1], k));
    const a = loadKey(s.arrow.from, sides[0]);
    load.set(a, (load.get(a) ?? 0) + 1);
    const b = loadKey(s.arrow.to, sides[1]);
    load.set(b, (load.get(b) ?? 0) + 1);
  };

  const choose = (s: Spec): Pick => {
    if (s.self) return { sides: ["right", "right"], k: 0.4, fixed: null };
    // A long arrow takes the facing sides and the plain bend: the most direct line across.
    const short = dist(centre(s.p), centre(s.q)) < 700;
    if (!short) return { sides: [facing(s.p, s.q), facing(s.q, s.p)], k: 0.4, fixed: null };
    // A short arrow may also leave and arrive off the middle of its sides, to slip through a gap.
    // With many arrows, only the middles are tried, so routing the whole map stays quick.
    const offsets: readonly (readonly [number, number])[] =
      specs.length > MANY
        ? [[0.5, 0.5]]
        : [
            [0.5, 0.5],
            [0.2, 0.2],
            [0.8, 0.8],
            [0.2, 0.8],
            [0.8, 0.2],
          ];
    let best: { score: number; pick: Pick } | undefined;
    for (const sa of SIDES)
      for (const sb of SIDES)
        for (const k of BENDS)
          for (const off of offsets) {
            const sides = [sa, sb] as const;
            const plain = off[0] === 0.5 && off[1] === 0.5;
            const same = s.sides && s.sides[0] === sa && s.sides[1] === sb;
            const f = plain && same && s.f ? s.f : off;
            // Plain unless another clears something.
            const extra = (k === 0.4 ? 0 : 25) + (plain ? 0 : 30);
            const score = scoreOf(
              s,
              geometry(s, sides, f[0], f[1], k),
              sides,
              best ? best.score : Infinity,
              extra,
            );
            if (!best || score < best.score)
              best = { score, pick: { sides, k, fixed: plain ? null : off } };
          }
    return best?.pick ?? { sides: [facing(s.p, s.q), facing(s.q, s.p)], k: 0.4, fixed: null };
  };

  // Shortest first, so the short arrows get the best sides.
  const order = specs
    .map((s, i) => [s, i] as const)
    .sort(
      ([m, i], [n, j]) => dist(centre(m.p), centre(m.q)) - dist(centre(n.p), centre(n.q)) || i - j,
    )
    .map(([s]) => s);

  // Spread the ends that share a side, in the order of their other ends, so arrows leave side by
  // side without crossing.
  const spread = (): void => {
    const groups = new Map<string, { s: Spec; end: 0 | 1; side: Side; other: Pt }[]>();
    for (const s of specs) {
      if (s.self || s.fixed || !s.sides) continue;
      for (const [b, side, end, other] of [
        [s.arrow.from, s.sides[0], 0, centre(s.q)],
        [s.arrow.to, s.sides[1], 1, centre(s.p)],
      ] as const) {
        const key = loadKey(b, side);
        groups.set(key, [...(groups.get(key) ?? []), { s, end, side, other }]);
      }
    }
    for (const list of groups.values()) {
      const axis = list[0]?.side === "left" || list[0]?.side === "right" ? 1 : 0;
      const sorted = list
        .map((g, i) => [g, i] as const)
        .sort(([m, i], [n, j]) => m.other[axis] - n.other[axis] || i - j)
        .map(([g]) => g);
      sorted.forEach((g, i) => {
        const f = g.s.f ?? [0.5, 0.5];
        f[g.end] = (i + 1) / (sorted.length + 1);
        g.s.f = f;
      });
    }
    for (const s of specs) {
      const f = s.f ?? [0.5, 0.5];
      if (s.self)
        setCurve(
          s,
          curveOf(
            portAt(s.p, "right", 0.3),
            DIR.right,
            portAt(s.p, "right", 0.75),
            DIR.right,
            true,
          ),
        );
      else if (s.sides) setCurve(s, geometry(s, s.sides, f[0], f[1], s.k));
    }
  };

  // Two passes, so earlier arrows can move once later ones are known; then spread, and again.
  for (let pass = 0; pass < 2; pass++) for (const s of order) place(s, choose(s));
  spread();
  for (let pass = 0; pass < 2; pass++) {
    for (const s of order) place(s, choose(s));
    spread();
  }

  // Each label sits on its own line, at the first point along it, middle first, that is clear of
  // every box and of the labels already placed.
  const taken: Rect[] = [];
  const clashes = (r: Rect, pad = 2): number =>
    solid.filter(
      (b) =>
        r.x < b.x + b.width - 1 &&
        r.x + r.width > b.x + 1 &&
        r.y < b.y + b.height - 1 &&
        r.y + r.height > b.y + 1,
    ).length *
      3 +
    taken.filter(
      (o) =>
        r.x < o.x + o.width + pad &&
        r.x + r.width + pad > o.x &&
        r.y < o.y + o.height + pad &&
        r.y + r.height + pad > o.y,
    ).length *
      2;
  const labels = new Map<Spec, Pt>();
  const byLength = specs
    .map((s, i) => [s, i] as const)
    .sort(([m, i], [n, j]) => lengthOf(m.pts ?? []) - lengthOf(n.pts ?? []) || i - j)
    .map(([s]) => s);
  for (const s of byLength) {
    if (!s.curve) continue;
    let best: { c: number; pt: Pt; r: Rect } | undefined;
    for (const t of [0.5, 0.42, 0.58, 0.34, 0.66, 0.26, 0.74, 0.18, 0.82]) {
      const pt = at(s.curve.c, t);
      const r = {
        x: pt[0] - s.labelW / 2,
        y: pt[1] - 8,
        width: s.labelW,
        height: LABEL.height,
      };
      const c = clashes(r);
      if (!best || c < best.c) best = { c, pt, r };
      if (!c) break;
    }
    if (best) {
      taken.push(best.r);
      labels.set(s, best.pt);
    }
  }

  return specs.flatMap((s) => {
    const curve = s.curve;
    if (!curve) return [];
    const [P, c1, c2, c3] = curve.c;
    const tail = curve.tail;
    const run: Pt = [tail[0] - c3[0], tail[1] - c3[1]];
    // The head points along the straight run; a run of no length points into the box.
    const into = s.sides ? DIR[s.sides[1]] : DIR.right;
    const way: Pt = Math.hypot(...run) > 1e-6 ? run : [-into[0], -into[1]];
    const label = labels.get(s) ?? at(curve.c, 0.5);
    return [
      {
        name: s.arrow.name,
        from: s.arrow.from,
        to: s.arrow.to,
        d: `M${fmt(P)} C${fmt(c1)} ${fmt(c2)} ${fmt(c3)} L${fmt(tail)}`,
        head: {
          x: round(tail[0]),
          y: round(tail[1]),
          angle: round((Math.atan2(way[1], way[0]) * 180) / Math.PI),
        },
        label: { x: round(label[0]), y: round(label[1]) },
      },
    ];
  });
}
