// Checks of routed arrows for the specs: where two arrows cross, and where one runs over another.
type P = readonly [number, number];

/** The corners of an arrow's path, read from its SVG: each rounded corner as its corner point. */
export function cornersOf(d: string): P[] {
  const out: P[] = [];
  for (const part of d.match(/[MLQ][^MLQ]*/g) ?? []) {
    const pts = part
      .slice(1)
      .trim()
      .split(" ")
      .map((xy): P => {
        const [x = 0, y = 0] = xy.split(",").map(Number);
        return [x, y];
      });
    // A rounded corner: the control point is the corner; its end continues the next run.
    out.push(...(part[0] === "Q" ? pts.slice(0, 1) : pts));
  }
  return out;
}

function segments(pts: readonly P[]): [P, P][] {
  return pts.slice(1).map((b, i) => [pts[i] ?? b, b]);
}

function cross(a: P, b: P, c: P, d: P): boolean {
  const den = (b[0] - a[0]) * (d[1] - c[1]) - (b[1] - a[1]) * (d[0] - c[0]);
  if (den === 0) return false;
  const t = ((c[0] - a[0]) * (d[1] - c[1]) - (c[1] - a[1]) * (d[0] - c[0])) / den;
  const u = ((c[0] - a[0]) * (b[1] - a[1]) - (c[1] - a[1]) * (b[0] - a[0])) / den;
  return t > 0.001 && t < 0.999 && u > 0.001 && u < 0.999;
}

// Two runs along the same axis that lie closer than `gap` and share more than `gap` of length.
function alongside(a: P, b: P, c: P, d: P, gap: number): boolean {
  for (const k of [0, 1] as const) {
    const o = k === 0 ? 1 : 0;
    if (a[o] !== b[o] || c[o] !== d[o]) continue;
    if (Math.abs(a[o] - c[o]) >= gap) continue;
    const lo = Math.max(Math.min(a[k], b[k]), Math.min(c[k], d[k]));
    const hi = Math.min(Math.max(a[k], b[k]), Math.max(c[k], d[k]));
    if (hi - lo > gap) return true;
  }
  return false;
}

/** Each pair of arrows that cross, and each pair where one runs closer than `gap` along another. */
export function clashesOf(
  routes: readonly { name: string; d: string }[],
  gap = 6,
): { crossings: string[]; hidden: string[] } {
  const crossings: string[] = [];
  const hidden: string[] = [];
  const segs = routes.map((r) => segments(cornersOf(r.d)));
  routes.forEach((r, i) =>
    routes.slice(i + 1).forEach((o, j) => {
      const mine = segs[i] ?? [];
      const theirs = segs[i + 1 + j] ?? [];
      const pairs = mine.flatMap(([a, b]) => theirs.map(([c, d]) => [a, b, c, d] as const));
      if (pairs.some(([a, b, c, d]) => cross(a, b, c, d))) crossings.push(`${r.name} × ${o.name}`);
      if (pairs.some(([a, b, c, d]) => alongside(a, b, c, d, gap)))
        hidden.push(`${r.name} = ${o.name}`);
    }),
  );
  return { crossings, hidden };
}

type R = {
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
};

/** Each arrow that runs under a box other than its own two, by the box's index. */
export function underOf(
  routes: readonly { name: string; from: string; to: string; d: string }[],
  boxes: ReadonlyMap<string, R>,
): string[] {
  const out: string[] = [];
  for (const r of routes) {
    const pts = cornersOf(r.d);
    for (const [name, b] of boxes) {
      if (name === r.from || name === r.to) continue;
      const hit = segments(pts).some(([a, c]) => {
        const x0 = Math.min(a[0], c[0]);
        const x1 = Math.max(a[0], c[0]);
        const y0 = Math.min(a[1], c[1]);
        const y1 = Math.max(a[1], c[1]);
        return x1 > b.x + 1 && x0 < b.x + b.width - 1 && y1 > b.y + 1 && y0 < b.y + b.height - 1;
      });
      if (hit) {
        out.push(`${r.name} under ${name}`);
      }
    }
  }
  return out;
}

/**
 * Each arrow whose line passes through an arrowhead: the last `head` of an arrow's path, and
 * `head` across it. An arrow's own head counts only against its other runs.
 */
export function headHitsOf(routes: readonly { name: string; d: string }[], head: number): string[] {
  const out: string[] = [];
  const zones = routes.map((r) => {
    const pts = cornersOf(r.d);
    const tip = pts[pts.length - 1] ?? [0, 0];
    const prev = pts[pts.length - 2] ?? tip;
    const dx = Math.sign(tip[0] - prev[0]);
    const dy = Math.sign(tip[1] - prev[1]);
    const back: P = [tip[0] - dx * head, tip[1] - dy * head];
    const half = head / 2;
    return {
      x0: Math.min(tip[0], back[0]) - (dx === 0 ? half : 0),
      x1: Math.max(tip[0], back[0]) + (dx === 0 ? half : 0),
      y0: Math.min(tip[1], back[1]) - (dy === 0 ? half : 0),
      y1: Math.max(tip[1], back[1]) + (dy === 0 ? half : 0),
    };
  });
  routes.forEach((r, i) => {
    const segs = segments(cornersOf(r.d));
    zones.forEach((z, j) => {
      const mine = i === j ? segs.slice(0, -1) : segs;
      const hit = mine.some(([a, c]) => {
        const x0 = Math.min(a[0], c[0]);
        const x1 = Math.max(a[0], c[0]);
        const y0 = Math.min(a[1], c[1]);
        const y1 = Math.max(a[1], c[1]);
        return x1 > z.x0 + 0.5 && x0 < z.x1 - 0.5 && y1 > z.y0 + 0.5 && y0 < z.y1 - 0.5;
      });
      if (hit) out.push(`${r.name} through the head of ${routes[j]?.name ?? ""}`);
    });
  });
  return out;
}
