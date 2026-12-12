// Small maps for the specs of the layout and the router.
import type { Anchor, Box, MapData, Rect } from "./layout";

export function box(
  name: string,
  band: string,
  more: { extends?: string; rows?: number; anchor?: Anchor; pkg?: string } = {},
): Box {
  return {
    name,
    sort: "kind",
    band,
    package: more.pkg ?? "@acme/platform",
    file: `defs/${band}.of.yaml`,
    tags: [],
    future: false,
    pending: false,
    ...(more.extends ? { extends: more.extends } : {}),
    rows: Array.from({ length: more.rows ?? 2 }, (_, i) => ({
      name: `field${i}`,
      sort: "field" as const,
      type: "string",
    })),
    style: { emphasis: "normal", collapsed: false },
    ...(more.anchor ? { anchor: more.anchor } : {}),
  };
}

export function mapOf(
  boxes: Box[],
  arrows: [string, string, string][] = [],
  bands: [string, string][] = [],
): MapData {
  const ids = bands.length
    ? bands
    : [...new Set(boxes.map((b) => b.band))].map(
        (id) => [id, "@acme/platform"] as [string, string],
      );
  const packages = [...new Set(["@acme/platform", ...ids.map(([, p]) => p)])];
  return {
    stylesheet: "default",
    title: "test",
    version: "1",
    packages: packages.map((name, i) => ({ name, own: i === 0, readme: "" })),
    bands: ids.map(([id, pkg]) => ({ id, title: `defs/${id}.of.yaml`, package: pkg })),
    boxes,
    arrows: arrows.map(([name, from, to]) => ({
      name,
      from,
      to,
      derived: false,
      style: { emphasis: "normal", collapsed: false },
    })),
    tags: [],
  };
}

export const inside = (inner: Rect, outer: Rect): boolean =>
  inner.x >= outer.x &&
  inner.y >= outer.y &&
  inner.x + inner.width <= outer.x + outer.width &&
  inner.y + inner.height <= outer.y + outer.height;

export const overlap = (a: Rect, b: Rect): boolean =>
  a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height;
