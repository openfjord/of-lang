// The arrows between packages: while a package is closed, the links between its boxes and the
// boxes of another package draw as one arrow, which says how many links it stands for.
import type { MapData } from "./layout";

export type PackageArrow = {
  /** The package of the boxes where the links start */
  readonly from: string;
  /** The package of the boxes where the links end */
  readonly to: string;
  /** The names of the links, in the map's order */
  readonly links: readonly string[];
};

/** Lists the arrows between packages, for each pair of packages of which one or both are closed. */
export function summarizeArrows(map: MapData, closed: ReadonlySet<string>): PackageArrow[] {
  const packageOf = new Map(map.boxes.map((b) => [b.name, b.package]));
  const byPair = new Map<string, { from: string; to: string; links: string[] }>();
  for (const a of map.arrows) {
    const from = packageOf.get(a.from);
    const to = packageOf.get(a.to);
    if (from === undefined || to === undefined || from === to) continue;
    if (!closed.has(from) && !closed.has(to)) continue;
    const key = `${from}\u0000${to}`;
    const pair = byPair.get(key) ?? { from, to, links: [] };
    pair.links.push(a.name);
    byPair.set(key, pair);
  }
  return [...byPair.values()];
}

/**
 * Finds the package of the map's own packages that the most other packages link to: the map puts
 * it in the middle. It needs links from two packages or more; a tie goes to the earlier package.
 */
export function findHub(map: MapData): string | undefined {
  const own = map.packages.filter((p) => p.own).map((p) => p.name);
  if (own.length < 3) return undefined;
  const pairs = summarizeArrows(map, new Set(own));
  let hub: string | undefined;
  let most = 1;
  for (const name of own) {
    const from = new Set(
      pairs.filter((a) => a.to === name && own.includes(a.from)).map((a) => a.from),
    );
    if (from.size > most) {
      hub = name;
      most = from.size;
    }
  }
  return hub;
}
