// The layout of a map: where each package, band and box goes. A port of the layout of the
// ontology's map page (layering.html), adapted to the map that `of-lang ui` sends. Pure
// functions: no React, no DOM, and the same input always gives the same output.
import type { components } from "../api/schema.gen";

type Schemas = components["schemas"];
export type MapData = Schemas["Map"];
export type Band = Schemas["Band"];
export type Box = Schemas["Box"];
export type Row = Schemas["Row"];
export type Anchor = Schemas["Anchor"];

export type Rect = {
  readonly x: number;
  readonly y: number;
  readonly width: number;
  readonly height: number;
};

export type Layout = {
  readonly width: number;
  readonly height: number;
  readonly packages: ReadonlyMap<string, Rect>;
  readonly bands: ReadonlyMap<string, Rect>;
  readonly boxes: ReadonlyMap<string, Rect>;
};

// The geometry of a box. The renderer draws with these, so it draws what the layout measured.
export const BOX = {
  /** A box is never narrower than this */
  minWidth: 240,
  /** A value type is never narrower than this: its rows are short */
  valueTypeMinWidth: 170,
  /** The line with the name and the sort label */
  header: 30,
  /** One row of a field or a link */
  row: 21,
  /** Below the last row */
  rowsPad: 6,
  /** Space between boxes in a band, across and down; the default gap of an anchor */
  gap: 48,
  /** The name's font size, bold monospace */
  nameFont: 12,
  /** The sort label's font size, small capitals on the right of the header */
  sortFont: 10,
  /** A row name's font size, monospace */
  rowFont: 11.5,
  /** The font size of a row's type and count, on the right of the row */
  noteFont: 10.5,
  /** The width of a character, as a share of the font size: text is measured by its length */
  charWidth: 0.6,
  /** The extra spacing of each letter of the sort label */
  sortSpacing: 0.4,
  /** The header's room besides the name and the sort label: the bar, the paddings, the gap */
  headerPad: 32,
  /** A row's room besides its name and note */
  rowPad: 18,
  /** Between a row's name and its note */
  noteGap: 8,
  /** A row's inset from the box's sides */
  rowInset: 8,
} as const;

// A band: its title sits on a strip above its boxes.
export const BAND = {
  header: 30,
  /** The baseline of the title, from the top of the band */
  label: 19,
  titleFont: 11,
  pad: 24,
  /** Between bands in a package */
  gap: 48,
} as const;

// A package: a tinted box with its name on top, holding its bands.
export const PACKAGE = {
  header: 62,
  /** The baseline of the name, from the top of the package */
  label: 30,
  titleFont: 18,
  pad: 28,
  /** Between the package and the column of its dependencies */
  gap: 60,
  /** Between two dependencies in their column */
  stack: 40,
  /** A closed package is a card that shows its README */
  cardWidth: 560,
  cardHeight: 420,
  /** The packages of the map wrap into a new row past this width */
  rowWidth: 2600,
} as const;

/** Room kept around a focused box, for its arrows */
export const FOCUS_MARGIN = 70;

/** Room around a box with many arrows: one lane of `width` for every `per` arrows past the first `per`, up to `max` */
export const LANE = { width: 36, per: 4, max: 240 } as const;

/** The room that a box with n arrows keeps on each side, so its arrows pass side by side. */
export function roomFor(n: number): number {
  return Math.min(LANE.max, Math.max(0, Math.ceil(n / LANE.per) - 1) * LANE.width);
}

const SORT_LABEL: Readonly<Record<Box["sort"], string>> = {
  kind: "kind",
  valueType: "value type",
  action: "action",
  actor: "actor",
};

/** What the header says on its right, as the layout measures it */
export function sortLabel(box: Box): string {
  return SORT_LABEL[box.sort];
}

/** A width estimated from the number of characters, so no DOM is needed */
export function textWidth(text: string, fontSize: number): number {
  return text.length * fontSize * BOX.charWidth;
}

/** The rows a box shows: none when the stylesheet collapses it */
export function visibleRows(box: Box): readonly Row[] {
  return box.style.collapsed ? [] : box.rows;
}

/** What a row says on its right: the type, then the count */
export function rowNote(row: Row): string {
  return [row.type, row.count].filter((s): s is string => Boolean(s)).join(" · ");
}

/** Where a band's boxes start: positions of anchors count from here */
export function bandOrigin(band: Rect): { x: number; y: number } {
  return { x: band.x + BAND.pad, y: band.y + BAND.header };
}

// A box is as wide as its name and sort label, and as each row's name and note, never less
// than the least width; as tall as its header and rows.
export function sizeBox(box: Box): { width: number; height: number } {
  const label = sortLabel(box).toUpperCase();
  const sortWidth = textWidth(label, BOX.sortFont) + label.length * BOX.sortSpacing;
  const rows = visibleRows(box);
  const rowWidths = rows.map((row) => {
    const note = rowNote(row);
    return (
      textWidth(row.name, BOX.rowFont) +
      (note ? textWidth(note, BOX.noteFont) + BOX.noteGap : 0) +
      BOX.rowPad
    );
  });
  const width = Math.max(
    box.sort === "valueType" ? BOX.valueTypeMinWidth : BOX.minWidth,
    textWidth(box.name, BOX.nameFont) + BOX.headerPad + sortWidth,
    ...rowWidths,
  );
  const height = rows.length ? BOX.header + rows.length * BOX.row + BOX.rowsPad : BOX.header;
  return { width: Math.ceil(width), height };
}

// ---- packing

type Pt = { x: number; y: number };
type Size = { readonly w: number; readonly h: number };
type Ancestry = ReadonlyMap<string, ReadonlySet<string>>;
type Packed = { readonly at: readonly Pt[]; readonly w: number; readonly h: number };

// Every kind each box extends, directly or not.
function ancestryOf(boxes: readonly Box[]): Ancestry {
  const parent = new Map(boxes.flatMap((b) => (b.extends ? [[b.name, b.extends] as const] : [])));
  return new Map(
    boxes.map((b) => {
      const seen = new Set<string>();
      for (let p = parent.get(b.name); p !== undefined && !seen.has(p); p = parent.get(p)) {
        seen.add(p);
      }
      return [b.name, seen];
    }),
  );
}

// must[i] lists the items that must come before item i: those holding a parent of what item i
// holds. A pair holding parents of each other both ways sets no rule.
function precedence(sets: readonly (readonly string[])[], ancestry: Ancestry): number[][] {
  const parentIn = (i: number, j: number): boolean =>
    (sets[i] ?? []).some((t) => (sets[j] ?? []).some((u) => ancestry.get(t)?.has(u) ?? false));
  return sets.map((_, i) =>
    sets.map((__, j) => j).filter((j) => j !== i && parentIn(i, j) && !parentIn(j, i)),
  );
}

// A stable order in which every item comes after the items it must follow. A cycle keeps the
// given order.
function parentsFirst(items: readonly number[], must: readonly (readonly number[])[]): number[] {
  const out: number[] = [];
  const placed = new Set<number>();
  while (out.length < items.length) {
    let pick = items.findIndex(
      (_, k) => !placed.has(k) && (must[k] ?? []).every((j) => placed.has(j)),
    );
    if (pick < 0) pick = items.findIndex((_, k) => !placed.has(k));
    placed.add(pick);
    out.push(items[pick] ?? 0);
  }
  return out;
}

type Column = { items: number[]; h: number; w: number };

// Pack into columns: each item into the first column with room under the height limit and of
// a like width, and never into a column before one holding an item it must follow.
function packAt(
  ordered: readonly number[],
  sizes: readonly Size[],
  limit: number,
  must: ReadonlyMap<number, readonly number[]>,
  gap: number,
): Column[] {
  const columns: Column[] = [];
  const columnOf = new Map<number, number>();
  for (const i of ordered) {
    const c = sizes[i] ?? { w: 0, h: 0 };
    const from = Math.max(0, ...(must.get(i) ?? []).map((p) => columnOf.get(p) ?? 0));
    const k = columns.findIndex(
      (col, n) =>
        n >= from && col.h + gap + c.h <= limit && col.w >= c.w * 0.75 && c.w >= col.w * 0.75,
    );
    const column = columns[k];
    if (column) {
      column.items.push(i);
      column.h += gap + c.h;
      column.w = Math.max(column.w, c.w);
      columnOf.set(i, k);
    } else {
      columns.push({ items: [i], h: c.h, w: c.w });
      columnOf.set(i, columns.length - 1);
    }
  }
  return columns;
}

const near = (a: Rect, b: Rect, gap: number): boolean =>
  a.x < b.x + b.width + gap &&
  b.x < a.x + a.width + gap &&
  a.y < b.y + b.height + gap &&
  b.y < a.y + a.height + gap;

// Put the columns down left to right. An item that would come near a fixed obstacle slides down
// past it, so packed boxes take only the space the anchored ones leave free.
function materialize(
  columns: readonly Column[],
  sizes: readonly Size[],
  obstacles: readonly Rect[],
  gap: number,
): Pt[] {
  const at: Pt[] = sizes.map(() => ({ x: 0, y: 0 }));
  let x = 0;
  for (const col of columns) {
    let y = 0;
    for (const i of col.items) {
      const c = sizes[i] ?? { w: 0, h: 0 };
      for (;;) {
        const r = { x, y, width: c.w, height: c.h };
        const blocker = obstacles.find((o) => near(r, o, gap));
        if (!blocker) break;
        y = blocker.y + blocker.height + gap;
      }
      at[i] = { x, y };
      y += c.h + gap;
    }
    x += col.w + gap;
  }
  return at;
}

function extent(rects: readonly Rect[]): { w: number; h: number } {
  return {
    w: Math.max(0, ...rects.map((r) => r.x + r.width)),
    h: Math.max(0, ...rects.map((r) => r.y + r.height)),
  };
}

// Several height limits are tried, and the one whose bounding box wastes least, near the wanted
// shape, is kept. Items go tallest first, parents before what extends them. With links between
// the items, pairs of items then swap places in the order while that brings linked items closer
// without wasting much more space.
function pack(
  sizes: readonly Size[],
  holds: readonly (readonly string[])[],
  aspect: number,
  ancestry: Ancestry,
  obstacles: readonly Rect[],
  gap: number,
  links: readonly (readonly [number, number])[] = [],
): Packed {
  const fixed = extent(obstacles);
  if (!sizes.length) return { at: [], w: fixed.w, h: fixed.h };
  const tallest = Math.max(...sizes.map((c) => c.h));
  const total = sizes.reduce((s, c) => s + c.h + gap, 0);
  const bySize = sizes
    .map((_, i) => i)
    .sort((a, b) => {
      const p = sizes[a] ?? { w: 0, h: 0 };
      const q = sizes[b] ?? { w: 0, h: 0 };
      return q.h - p.h || q.w - p.w || a - b;
    });
  const ordered = parentsFirst(
    bySize,
    precedence(
      bySize.map((i) => holds[i] ?? []),
      ancestry,
    ),
  );
  const rule = precedence(
    ordered.map((i) => holds[i] ?? []),
    ancestry,
  );
  const must = new Map(ordered.map((i, k) => [i, (rule[k] ?? []).map((j) => ordered[j] ?? 0)]));
  type Scored = Packed & { score: number };
  const lengthOf = (at: readonly Pt[]): number =>
    links.reduce((s, [i, j]) => {
      const a = at[i] ?? { x: 0, y: 0 };
      const b = at[j] ?? { x: 0, y: 0 };
      const p = sizes[i] ?? { w: 0, h: 0 };
      const q = sizes[j] ?? { w: 0, h: 0 };
      return s + Math.hypot(a.x + p.w / 2 - b.x - q.w / 2, a.y + p.h / 2 - b.y - q.h / 2);
    }, 0);
  const evaluate = (order: readonly number[], steps: number): Scored => {
    let best: Scored = { at: [], w: 0, h: 0, score: Infinity };
    for (let i = 0; i <= steps; i++) {
      const limit = tallest + ((total - tallest) * i) / steps;
      const at = materialize(packAt(order, sizes, limit, must, gap), sizes, obstacles, gap);
      const rects = [
        ...obstacles,
        ...at.map((p, k) => ({ ...p, width: sizes[k]?.w ?? 0, height: sizes[k]?.h ?? 0 })),
      ];
      const { w, h } = extent(rects);
      const area = w * h * (1 + 0.6 * Math.abs(Math.log(w / Math.max(h, 1) / aspect)));
      const score = links.length > 0 ? area * Math.pow(1 + lengthOf(at), 0.8) : area;
      if (score < best.score) best = { at, w, h, score };
    }
    return best;
  };
  let order = ordered;
  let best = evaluate(order, 40);
  if (links.length > 0 && sizes.length > 2) {
    // An order is allowed only if every item still comes after the items it must follow.
    const allowed = (o: readonly number[]): boolean =>
      o.every((i, at) => (must.get(i) ?? []).every((j) => o.indexOf(j) < at));
    for (let round = 0, improved = true; improved && round < 4; round++) {
      improved = false;
      for (let a = 0; a < order.length; a++)
        for (let b = a + 1; b < order.length; b++) {
          const o = [...order];
          [o[a], o[b]] = [o[b] ?? 0, o[a] ?? 0];
          if (!allowed(o)) continue;
          const r = evaluate(o, 10);
          if (r.score < best.score) {
            best = r;
            order = o;
            improved = true;
          }
        }
    }
  }
  return Number.isFinite(best.score) ? best : { at: [], w: 0, h: 0 };
}

// ---- a band: anchored boxes first, the rest packed around them

type NextTo = { readonly target: string; readonly side: Side; readonly gap: number };
type Side = "rightOf" | "leftOf" | "above" | "below";
const SIDES: readonly Side[] = ["rightOf", "leftOf", "above", "below"];

function nextToOf(anchor: Anchor | undefined): NextTo | undefined {
  if (!anchor || "x" in anchor) return undefined;
  const side = SIDES.find((s) => anchor[s] !== undefined);
  const target = side && anchor[side];
  if (!side || !target) return undefined;
  return { target, side, gap: anchor.gap ?? BOX.gap };
}

function positionOf(anchor: Anchor | undefined): Pt | undefined {
  return anchor && "x" in anchor && "y" in anchor ? { x: anchor.x, y: anchor.y } : undefined;
}

type BandContent = {
  readonly at: ReadonlyMap<string, Rect>;
  readonly w: number;
  readonly h: number;
};

// Where each box of one band goes, from the band's content origin, with nothing focused.
// Each box is laid out with its room around it, and drawn inside that room.
function layoutBand(
  boxes: readonly Box[],
  ancestry: Ancestry,
  room: (name: string) => number,
  arrows: MapData["arrows"],
): BandContent {
  const size = new Map(
    boxes.map((b) => {
      const s = sizeBox(b);
      const m = room(b.name);
      return [b.name, { width: s.width + 2 * m, height: s.height + 2 * m }];
    }),
  );
  const byName = new Map(boxes.map((b) => [b.name, b]));
  // A next-to anchor counts only when its box is in the same band.
  const link = new Map<string, NextTo>();
  for (const b of boxes) {
    const n = nextToOf(b.anchor);
    if (n && n.target !== b.name && byName.has(n.target)) link.set(b.name, n);
  }
  // Break cycles: the anchor that leads back to a box being resolved is dropped.
  const state = new Map<string, "visiting" | "done">();
  const visit = (name: string): void => {
    state.set(name, "visiting");
    const n = link.get(name);
    if (n) {
      const s = state.get(n.target);
      if (s === "visiting") link.delete(name);
      else if (!s) visit(n.target);
    }
    state.set(name, "done");
  };
  for (const b of boxes) if (!state.has(b.name)) visit(b.name);

  const rootOf = (name: string): string => {
    let r = name;
    for (let n = link.get(r); n; n = link.get(r)) r = n.target;
    return r;
  };
  // Each box relative to its root: a root with a position sits there; any other root at 0, 0,
  // and its cluster packs as one piece. Of two boxes on one side of a box, the later goes past
  // the earlier, so each side keeps the last box placed there.
  const rel = new Map<string, Rect>();
  const last = new Map<string, string>();
  const place = (name: string): Rect => {
    const known = rel.get(name);
    if (known) return known;
    const { width, height } = size.get(name) ?? { width: 0, height: 0 };
    const n = link.get(name);
    let at: Pt;
    if (!n) {
      // A pinned box is drawn where it is pinned: its room is around it.
      const pin = positionOf(byName.get(name)?.anchor);
      const m = room(name);
      at = pin ? { x: pin.x - m, y: pin.y - m } : { x: 0, y: 0 };
    } else {
      place(n.target);
      const key = `${n.target}\u0000${n.side}`;
      const ref = rel.get(last.get(key) ?? n.target) ?? { x: 0, y: 0, width: 0, height: 0 };
      at = {
        rightOf: { x: ref.x + ref.width + n.gap, y: ref.y },
        leftOf: { x: ref.x - n.gap - width, y: ref.y },
        below: { x: ref.x, y: ref.y + ref.height + n.gap },
        above: { x: ref.x, y: ref.y - n.gap - height },
      }[n.side];
      last.set(key, name);
    }
    const r = { ...at, width, height };
    rel.set(name, r);
    return r;
  };
  for (const b of boxes) place(b.name);

  const clusters = new Map<string, string[]>();
  for (const b of boxes) {
    const r = rootOf(b.name);
    clusters.set(r, [...(clusters.get(r) ?? []), b.name]);
  }
  const fixedRoots = [...clusters.keys()].filter((r) => positionOf(byName.get(r)?.anchor));
  const floating = [...clusters.entries()].filter(([r]) => !fixedRoots.includes(r));

  // Anchored boxes keep their places; when one lands left of or above the origin, the whole
  // band's content shifts so nothing sticks out of the band.
  const fixedRects = fixedRoots.flatMap((r) =>
    (clusters.get(r) ?? []).map((n) => [n, rel.get(n)] as const),
  );
  const dx = Math.max(0, -Math.min(0, ...fixedRects.map(([, r]) => r?.x ?? 0)));
  const dy = Math.max(0, -Math.min(0, ...fixedRects.map(([, r]) => r?.y ?? 0)));
  const at = new Map<string, Rect>();
  for (const [n, r] of fixedRects) if (r) at.set(n, { ...r, x: r.x + dx, y: r.y + dy });

  // A floating cluster is one unit, its members at offsets from its corner.
  const units = floating.map(([, members]) => {
    const rects = members.map(
      (n) => [n, rel.get(n) ?? { x: 0, y: 0, width: 0, height: 0 }] as const,
    );
    const x0 = Math.min(...rects.map(([, r]) => r.x));
    const y0 = Math.min(...rects.map(([, r]) => r.y));
    const inner = rects.map(([n, r]) => [n, { ...r, x: r.x - x0, y: r.y - y0 }] as const);
    const e = extent(inner.map(([, r]) => r));
    return { members: inner, size: { w: e.w, h: e.h } };
  });
  // The links between the units: arrows between their boxes.
  const unitOf = new Map(units.flatMap((u, i) => u.members.map(([n]) => [n, i] as const)));
  const unitLinks = arrows.flatMap((a) => {
    const i = unitOf.get(a.from);
    const j = unitOf.get(a.to);
    return i !== undefined && j !== undefined && i !== j ? [[i, j] as const] : [];
  });
  const packed = pack(
    units.map((u) => u.size),
    units.map((u) => u.members.map(([n]) => n)),
    1.0,
    ancestry,
    [...at.values()],
    BOX.gap,
    unitLinks,
  );
  units.forEach((u, i) => {
    const p = packed.at[i] ?? { x: 0, y: 0 };
    for (const [n, r] of u.members) at.set(n, { ...r, x: r.x + p.x, y: r.y + p.y });
  });
  const e = extent([...at.values()]);
  const drawn = new Map<string, Rect>();
  for (const [n, r] of at) {
    const m = room(n);
    drawn.set(n, { x: r.x + m, y: r.y + m, width: r.width - 2 * m, height: r.height - 2 * m });
  }
  return { at: drawn, w: e.w, h: e.h };
}

// ---- room around focused items

type Slot = { x: number; y: number; w: number; h: number };

// Grow one item by (dw, dh) without rearranging: items in a later column slide right, items
// further down the same column slide down.
function slide(items: readonly Slot[], grown: Slot, dw: number, dh: number): void {
  for (const s of items) {
    if (s === grown) continue;
    if (s.x >= grown.x + grown.w - 1) s.x += dw;
    else if (s.x < grown.x + grown.w && s.x + s.w > grown.x && s.y >= grown.y + grown.h - 1)
      s.y += dh;
  }
  grown.w += dw;
  grown.h += dh;
}

// ---- bands in a package: kept close where arrows join them

type BandUnit = {
  readonly band: Band;
  readonly content: BandContent;
  readonly w: number;
  readonly h: number;
};

function bandBox(band: Band, content: BandContent): BandUnit {
  const title = textWidth(band.title, BAND.titleFont) + 2 * BAND.pad;
  const w = Math.max(content.w, 0) + 2 * BAND.pad;
  return {
    band,
    content,
    w: Math.ceil(Math.max(w, title, BOX.minWidth + 2 * BAND.pad)),
    h: BAND.header + Math.max(content.h, 24) + BAND.pad,
  };
}

// Try many orders of the bands, each packed into columns in that order, and keep the one that is
// compact and whose arrows are shortest: shorter arrows cross less and run behind fewer boxes.
function arrange(
  kids: readonly BandUnit[],
  arrows: readonly MapData["arrows"][number][],
  ancestry: Ancestry,
  aspect: number,
): Packed | undefined {
  if (kids.length < 3) return undefined;
  const own = new Map<string, readonly [number, Pt]>();
  kids.forEach((k, i) => {
    for (const [n, r] of k.content.at)
      own.set(n, [i, { x: BAND.pad + r.x + r.width / 2, y: BAND.header + r.y + r.height / 2 }]);
  });
  const links = arrows.flatMap((a) => {
    const p = own.get(a.from);
    const q = own.get(a.to);
    return p && q && p[0] !== q[0] ? [[p, q] as const] : [];
  });
  if (!links.length) return undefined;
  const gap = BAND.gap;
  const packOrdered = (order: readonly number[], limit: number): Packed => {
    const cols: Column[] = [];
    let col: Column | undefined;
    for (const i of order) {
      const c = kids[i];
      if (!c) continue;
      if (!col || col.h + gap + c.h > limit) {
        col = { items: [], h: -gap, w: 0 };
        cols.push(col);
      }
      col.items.push(i);
      col.h += gap + c.h;
      col.w = Math.max(col.w, c.w);
    }
    const at: Pt[] = kids.map(() => ({ x: 0, y: 0 }));
    let x = 0;
    for (const cl of cols) {
      let y = 0;
      for (const i of cl.items) {
        at[i] = { x, y };
        y += (kids[i]?.h ?? 0) + gap;
      }
      x += cl.w + gap;
    }
    return { at, w: x - gap, h: Math.max(...cols.map((cl) => cl.h)) };
  };
  const tallest = Math.max(...kids.map((c) => c.h));
  const total = kids.reduce((s, c) => s + c.h + gap, 0);
  const must = precedence(
    kids.map((k) => [...k.content.at.keys()]),
    ancestry,
  );
  // An order is allowed only if every band comes after the bands it must follow.
  const allowed = (order: readonly number[]): boolean =>
    order.every((i, at) => (must[i] ?? []).every((j) => order.indexOf(j) < at));
  type Scored = Packed & { score: number };
  const evaluate = (order: readonly number[]): Scored => {
    let best: Scored = { at: [], w: 0, h: 0, score: Infinity };
    if (!allowed(order)) return best;
    for (let k = 0; k <= 24; k++) {
      const l = packOrdered(order, tallest + ((total - tallest) * k) / 24);
      const area = l.w * l.h * (1 + 0.6 * Math.abs(Math.log(l.w / l.h / aspect)));
      let length = 0;
      for (const [[ia, pa], [ib, pb]] of links) {
        const a = l.at[ia] ?? { x: 0, y: 0 };
        const b = l.at[ib] ?? { x: 0, y: 0 };
        length += Math.hypot(a.x + pa.x - b.x - pb.x, a.y + pa.y - b.y - pb.y);
      }
      const score = area * Math.pow(length, 0.8);
      if (score < best.score) best = { ...l, score };
    }
    return best;
  };
  // A fixed seed, so the map comes out the same each time.
  let seed = 7;
  const rand = (): number => (seed = (seed * 16807) % 2147483647) / 2147483647;
  let order = parentsFirst(
    kids.map((_, i) => i),
    must,
  );
  let best = evaluate(order);
  for (let n = 0; n < 300; n++) {
    const o = [...order];
    for (let i = o.length - 1; i > 0; i--) {
      const j = Math.floor(rand() * (i + 1));
      [o[i], o[j]] = [o[j] ?? 0, o[i] ?? 0];
    }
    const r = evaluate(o);
    if (r.score < best.score) {
      best = r;
      order = o;
    }
  }
  // Then swap pairs while that still helps.
  for (let improved = true; improved;) {
    improved = false;
    for (let i = 0; i < order.length; i++)
      for (let j = i + 1; j < order.length; j++) {
        const o = [...order];
        [o[i], o[j]] = [o[j] ?? 0, o[i] ?? 0];
        const r = evaluate(o);
        if (r.score < best.score) {
          best = r;
          order = o;
          improved = true;
        }
      }
  }
  return Number.isFinite(best.score) ? best : undefined;
}

// ---- the map

type PackageLayout = {
  readonly name: string;
  readonly w: number;
  readonly h: number;
  readonly bands: readonly (Slot & { readonly id: string })[];
  readonly boxes: readonly (Slot & { readonly name: string; readonly band: string })[];
};

function layoutPackage(
  name: string,
  bands: readonly BandUnit[],
  arrows: MapData["arrows"],
  ancestry: Ancestry,
  focus: ReadonlySet<string>,
): PackageLayout {
  const bandSlots = placeBands(bands, arrows, ancestry);
  const boxSlots = bands.flatMap((b) =>
    [...b.content.at].map(([n, r]) => ({
      name: n,
      band: b.band.id,
      x: r.x,
      y: r.y,
      w: r.width,
      h: r.height,
    })),
  );
  // Grow each focused box by the margin on every side, inside its band, and the band with it;
  // then make room for each grown band in the package.
  const rectOf = (s: Slot): Rect => ({ x: s.x, y: s.y, width: s.w, height: s.h });
  bands.forEach((b, i) => {
    const slots = boxSlots.filter((s) => s.band === b.band.id);
    const grown = slots.filter((s) => focus.has(s.name));
    if (!grown.length) return;
    const before = extent(slots.map(rectOf));
    for (const s of grown) slide(slots, s, 2 * FOCUS_MARGIN, 2 * FOCUS_MARGIN);
    const after = extent(slots.map(rectOf));
    // The slot grew; the box sits in its middle.
    for (const s of grown) {
      s.x += FOCUS_MARGIN;
      s.y += FOCUS_MARGIN;
      s.w -= 2 * FOCUS_MARGIN;
      s.h -= 2 * FOCUS_MARGIN;
    }
    const slot = bandSlots[i];
    if (slot) slide(bandSlots, slot, after.w - before.w, after.h - before.h);
  });
  const e = extent(bandSlots.map((s) => ({ x: s.x, y: s.y, width: s.w, height: s.h })));
  const title = textWidth(name, PACKAGE.titleFont) + 2 * PACKAGE.pad;
  return {
    name,
    w: Math.ceil(Math.max(e.w + 2 * PACKAGE.pad, title)),
    h: PACKAGE.header + Math.max(e.h, 24) + PACKAGE.pad,
    bands: bandSlots,
    boxes: boxSlots,
  };
}

// Bands that the stylesheet pins go where it says; the others pack around them, kept close
// where arrows join them when nothing is pinned.
function placeBands(
  bands: readonly BandUnit[],
  arrows: MapData["arrows"],
  ancestry: Ancestry,
): { id: string; x: number; y: number; w: number; h: number }[] {
  const pinned = bands.filter((b) => b.band.anchor !== undefined);
  const free = bands.filter((b) => b.band.anchor === undefined);
  const fixed: Rect[] = pinned.map((b) => ({
    x: b.band.anchor?.x ?? 0,
    y: b.band.anchor?.y ?? 0,
    width: b.w,
    height: b.h,
  }));
  const packed =
    (pinned.length === 0 ? arrange(free, arrows, ancestry, 0.8) : undefined) ??
    pack(
      free.map((b) => ({ w: b.w, h: b.h })),
      free.map((b) => [...b.content.at.keys()]),
      0.8,
      ancestry,
      fixed,
      BAND.gap,
    );
  return bands.map((b) => {
    const i = free.indexOf(b);
    const p = i < 0 ? { x: b.band.anchor?.x ?? 0, y: b.band.anchor?.y ?? 0 } : packed.at[i];
    return { id: b.band.id, x: p?.x ?? 0, y: p?.y ?? 0, w: b.w, h: b.h };
  });
}

// Move a rectangle along one axis until it overlaps none of the others.
function clear(r: Rect, others: readonly Rect[], axis: "x" | "y", gap: number): Rect {
  let at = r;
  for (;;) {
    const hit = others.find(
      (o) =>
        at.x < o.x + o.width &&
        o.x < at.x + at.width &&
        at.y < o.y + o.height &&
        o.y < at.y + at.height,
    );
    if (hit === undefined) return at;
    at =
      axis === "x" ? { ...at, x: hit.x + hit.width + gap } : { ...at, y: hit.y + hit.height + gap };
  }
}

type Sized = { readonly name: string; readonly w: number; readonly h: number };

// The packages around the hub, clockwise from the top left, by where the hub's boxes that each
// links to lie, seen from the hub's middle: so each package goes to the side of the hub nearest
// the boxes it links to. A package with no link to the hub keeps its place after the others.
function byDirection<P extends PackageLayout>(
  hub: PackageLayout,
  others: readonly P[],
  arrows: MapData["arrows"],
  boxes: MapData["boxes"],
): P[] {
  const bandAt = new Map(hub.bands.map((b) => [b.id, b]));
  const middleOf = new Map(
    hub.boxes.map((b) => {
      const band = bandAt.get(b.band);
      const x = (band?.x ?? 0) + BAND.pad + b.x + b.w / 2;
      const y = (band?.y ?? 0) + BAND.header + b.y + b.h / 2;
      return [b.name, { x, y }] as const;
    }),
  );
  const mid = { x: hub.w / 2, y: hub.h / 2 };
  const angleOf = (p: P): number | undefined => {
    // Its boxes, open or closed.
    const mine = new Set(boxes.filter((b) => b.package === p.name).map((b) => b.name));
    let x = 0;
    let y = 0;
    let n = 0;
    for (const a of arrows) {
      const there = mine.has(a.from) ? a.to : mine.has(a.to) ? a.from : undefined;
      const at = there === undefined ? undefined : middleOf.get(there);
      if (!at) continue;
      x += at.x;
      y += at.y;
      n++;
    }
    if (n === 0) return undefined;
    // Clockwise from the top left, on the screen, where y grows downward.
    const turn = Math.atan2(y / n - mid.y, x / n - mid.x) + (3 * Math.PI) / 4;
    return (turn + 2 * Math.PI) % (2 * Math.PI);
  };
  const keyed = others.map((p, i) => ({ p, i, a: angleOf(p) }));
  let order = keyed
    .sort((u, v) => (u.a ?? Infinity) - (v.a ?? Infinity) || u.i - v.i)
    .map((k) => k.p);

  // Then pairs of packages swap places while that makes the links shorter in all: from each
  // package to the boxes of the hub it links to, or to the hub's middle while the hub is closed,
  // and between the packages around it, one for each pair that links, as their arrow is drawn
  // while they are closed.
  const packageOf = new Map(boxes.map((b) => [b.name, b.package]));
  const toHub = new Map<string, Pt[]>();
  const pairs = new Map<string, readonly [string, string]>();
  for (const a of arrows) {
    const pf = packageOf.get(a.from);
    const pt = packageOf.get(a.to);
    if (pf === undefined || pt === undefined || pf === pt) continue;
    if (pf === hub.name || pt === hub.name) {
      const other = pf === hub.name ? pt : pf;
      const at = middleOf.get(pf === hub.name ? a.from : a.to) ?? mid;
      toHub.set(other, [...(toHub.get(other) ?? []), at]);
    } else {
      const [first, second] = pf < pt ? [pf, pt] : [pt, pf];
      pairs.set(`${first}\u0000${second}`, [first, second]);
    }
  }
  const links = [...pairs.values()];
  const lengthOf = (o: readonly P[]): number => {
    const at = placeAround(hub, o);
    const middle = (p: Sized): Pt => {
      const a = at.get(p.name) ?? { x: 0, y: 0 };
      return { x: a.x + p.w / 2, y: a.y + p.h / 2 };
    };
    const byName = new Map(o.map((p) => [p.name, p]));
    let sum = 0;
    for (const p of o) {
      const m = middle(p);
      for (const h of toHub.get(p.name) ?? []) sum += Math.hypot(m.x - h.x, m.y - h.y);
    }
    for (const [a, b] of links) {
      const pa = byName.get(a);
      const pb = byName.get(b);
      if (!pa || !pb) continue;
      const ma = middle(pa);
      const mb = middle(pb);
      sum += Math.hypot(ma.x - mb.x, ma.y - mb.y) * 4;
    }
    return sum;
  };
  let best = lengthOf(order);
  for (let improved = true; improved;) {
    improved = false;
    for (let i = 0; i < order.length; i++)
      for (let j = i + 1; j < order.length; j++) {
        const o = [...order];
        const a = o[i];
        const b = o[j];
        if (a === undefined || b === undefined) continue;
        o[i] = b;
        o[j] = a;
        const l = lengthOf(o);
        if (l < best - 1e-6) {
          best = l;
          order = o;
          improved = true;
        }
      }
  }
  return order;
}

// The other packages around the hub, clockwise from the top left: a row above, a column on each
// side and a row below. The columns sit beside the hub, and the rows above and below everything.
function placeAround(hub: Sized, others: readonly Sized[]): Map<string, Pt> {
  const gap = PACKAGE.gap * 2;
  const n = others.length;
  const right = n >= 2 ? Math.max(1, Math.floor(n / 4)) : 0;
  const left = n >= 4 ? Math.floor(n / 4) : 0;
  const top = Math.ceil((n - right - left) / 2);
  const groups = {
    top: others.slice(0, top),
    right: others.slice(top, top + right),
    bottom: others.slice(top + right, n - left).reverse(),
    left: others.slice(n - left).reverse(),
  };
  const out = new Map<string, Pt>([[hub.name, { x: 0, y: 0 }]]);
  const middle = hub.h / 2;
  const column = (items: readonly Sized[], x: (p: Sized) => number) => {
    const height = items.reduce((s, p) => s + p.h, 0) + gap * Math.max(0, items.length - 1);
    let y = middle - height / 2;
    for (const p of items) {
      out.set(p.name, { x: x(p), y });
      y += p.h + gap;
    }
    return { top: middle - height / 2, bottom: middle + height / 2 };
  };
  const r = column(groups.right, () => hub.w + gap);
  const l = column(groups.left, (p) => -gap - p.w);
  const above = Math.min(0, r.top, l.top) - gap;
  const below = Math.max(hub.h, r.bottom, l.bottom) + gap;
  const row = (items: readonly Sized[], y: (p: Sized) => number) => {
    const width = items.reduce((s, p) => s + p.w, 0) + gap * Math.max(0, items.length - 1);
    let x = hub.w / 2 - width / 2;
    for (const p of items) {
      out.set(p.name, { x, y: y(p) });
      x += p.w + gap;
    }
  };
  row(groups.top, (p) => above - p.h);
  row(groups.bottom, () => below);
  return out;
}

// The package is the large box on the left; each dependency is a smaller box in a column to its
// right. Inside each, bands pack as the files of a namespace do, and boxes pack inside bands.
// With a hub, the hub is in the middle and the other own packages are around it.
export function layoutMap(
  map: MapData,
  focus: ReadonlySet<string> = new Set(),
  closed: ReadonlySet<string> = new Set(),
  hub?: string,
): Layout {
  const ancestry = ancestryOf(map.boxes);
  const ends = new Map<string, number>();
  for (const a of map.arrows) {
    ends.set(a.from, (ends.get(a.from) ?? 0) + 1);
    ends.set(a.to, (ends.get(a.to) ?? 0) + 1);
  }
  const room = (name: string): number => roomFor(ends.get(name) ?? 0);
  const bandIds = new Set(map.bands.map((b) => b.id));
  const inBand = new Map<string, Box[]>();
  for (const b of map.boxes) {
    if (!bandIds.has(b.band)) continue;
    inBand.set(b.band, [...(inBand.get(b.band) ?? []), b]);
  }
  // Packages in the map's order, then any package a band names that the list leaves out.
  const names = [
    ...new Set([...map.packages.map((p) => p.name), ...map.bands.map((b) => b.package)]),
  ];
  const own = new Set(map.packages.filter((p) => p.own).map((p) => p.name));
  const packages = names.map((name) =>
    closed.has(name)
      ? {
          name,
          w: PACKAGE.cardWidth,
          h: PACKAGE.header + PACKAGE.cardHeight + PACKAGE.pad,
          bands: [],
          boxes: [],
        }
      : layoutPackage(
          name,
          map.bands
            .filter((b) => b.package === name)
            .map((b) => bandBox(b, layoutBand(inBand.get(b.id) ?? [], ancestry, room, map.arrows))),
          map.arrows,
          ancestry,
          focus,
        ),
  );
  const ownPackages = packages.filter((p) => own.has(p.name));
  const deps = packages.filter((p) => !own.has(p.name));
  // A package that the stylesheet pins goes where it says; the others line up around it.
  const pins = new Map(
    map.packages.flatMap((p) => (p.anchor ? [[p.name, { x: p.anchor.x, y: p.anchor.y }]] : [])),
  );
  // Pinned packages are settled from the top: one that would land on another, as an open
  // package can on the pin it got while closed, moves down until it is clear.
  const placed = new Map<string, Pt>();
  const taken: Rect[] = [];
  const pinned = packages
    .filter((p) => pins.has(p.name))
    .map((p) => ({ p, at: pins.get(p.name) ?? { x: 0, y: 0 } }))
    .sort((a, b) => a.at.y - b.at.y || a.at.x - b.at.x || (a.p.name < b.p.name ? -1 : 1));
  for (const { p, at } of pinned) {
    const r = clear({ ...at, width: p.w, height: p.h }, taken, "y", PACKAGE.stack);
    placed.set(p.name, { x: r.x, y: r.y });
    taken.push(r);
  }
  const center = ownPackages.find((p) => p.name === hub);
  if (center !== undefined) {
    const around = placeAround(
      center,
      byDirection(
        center,
        ownPackages.filter((p) => p !== center),
        map.arrows,
        map.boxes,
      ),
    );
    const left = Math.min(...[...around.values()].map((a) => a.x));
    const top = Math.min(...[...around.values()].map((a) => a.y));
    for (const p of ownPackages) {
      if (pins.has(p.name)) continue;
      const a = around.get(p.name) ?? { x: 0, y: 0 };
      const r = clear(
        { x: a.x - left, y: a.y - top, width: p.w, height: p.h },
        taken,
        "x",
        PACKAGE.gap,
      );
      placed.set(p.name, { x: r.x, y: r.y });
      taken.push(r);
    }
  }
  let x = 0;
  let row = 0;
  let rowHeight = 0;
  for (const p of center === undefined ? ownPackages : []) {
    if (pins.has(p.name)) continue;
    if (x > 0 && x + p.w > PACKAGE.rowWidth) {
      x = 0;
      row += rowHeight + PACKAGE.gap;
      rowHeight = 0;
    }
    const r = clear({ x, y: row, width: p.w, height: p.h }, taken, "x", PACKAGE.gap);
    placed.set(p.name, { x: r.x, y: r.y });
    taken.push(r);
    x = r.x + p.w + PACKAGE.gap;
    rowHeight = Math.max(rowHeight, p.h);
  }
  x = Math.max(0, ...taken.map((r) => r.x + r.width + PACKAGE.gap));
  let y = 0;
  for (const p of deps) {
    if (pins.has(p.name)) continue;
    const r = clear({ x, y, width: p.w, height: p.h }, taken, "y", PACKAGE.stack);
    placed.set(p.name, { x: r.x, y: r.y });
    taken.push(r);
    y = r.y + p.h + PACKAGE.stack;
  }

  const pkgRects = new Map<string, Rect>();
  const bandRects = new Map<string, Rect>();
  const boxRects = new Map<string, Rect>();
  for (const p of packages) {
    const at = placed.get(p.name) ?? { x: 0, y: 0 };
    pkgRects.set(p.name, { x: at.x, y: at.y, width: p.w, height: p.h });
    const inner = { x: at.x + PACKAGE.pad, y: at.y + PACKAGE.header };
    const bandAt = new Map<string, Pt>();
    for (const b of p.bands) {
      const r = { x: inner.x + b.x, y: inner.y + b.y, width: b.w, height: b.h };
      bandRects.set(b.id, r);
      bandAt.set(b.id, bandOrigin(r));
    }
    for (const b of p.boxes) {
      const o = bandAt.get(b.band) ?? { x: 0, y: 0 };
      boxRects.set(b.name, { x: o.x + b.x, y: o.y + b.y, width: b.w, height: b.h });
    }
  }
  const all = extent([...pkgRects.values()]);
  return { width: all.w, height: all.h, packages: pkgRects, bands: bandRects, boxes: boxRects };
}
