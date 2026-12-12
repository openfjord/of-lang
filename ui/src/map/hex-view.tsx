// A prototype of the map on hexagons, laid out by hex.ts: each definition is a cell, each file an
// area of cells inside its package's area. It draws in layers by zoom, as the map does: names of
// cells where they fit, and further out the names of files, then of packages. Click a cell to
// select its definition and draw its arrows. Scrolling and dragging the background pan, a pinch
// (or a wheel with Ctrl held) zooms. Nothing is pinned or dragged here yet.
//
// It has two modes. Flat: the board seen from straight above, arrows as straight lines. 2.5D:
// the board seen in perspective, as in a photo of a board game (cameraOf), every cell
// a thin tile; the selected cell and the cells at the other ends of
// the arrows drawn stand raised, each by its number of links, and arrows are arcs from the top
// of one raised cell to the top of another.
import { select } from "d3-selection";
import { zoom, zoomIdentity, zoomTransform, type ZoomTransform } from "d3-zoom";
import { useEffect, useMemo, useRef, useState } from "react";

import {
  arcPointsOf,
  cameraOf,
  bordersOf,
  centreOf,
  cornersOf,
  drawnRadiusOf,
  HEX,
  fileNamesOf,
  layoutHex,
  liftOf,
  placeLabels,
  placeNames,
  type Cell,
  zoomLevelOf,
  insetCornersOf,
  neighboursOf,
} from "./hex";
import { fitPlace, isReadable, PLACE } from "./layers";
import { sortLabel, type Box, type MapData } from "./layout";
import { findHub } from "./summary";
import { grainOf } from "./textures";

type Props = {
  readonly map: MapData;
  readonly selected: string | undefined;
  readonly hiddenTags: ReadonlySet<string>;
  readonly showAllArrows: boolean;
  readonly onSelect: (name: string | undefined) => void;
  /** Draw in 2.5D: in perspective, with raised cells and arcs; else flat */
  readonly depth: boolean;
};

// The size of a cell's name in map units, when that is larger than its least size on the screen;
// and of the sort label under it, shown only while it can be read.
const NAME_FONT = 14;
const SORT_FONT = 9;
// The width of an arrow on the screen, in pixels, at any zoom: its head scales with it.
const ARROW_WIDTH = 2;
// The map's font, as .map sets it in styles.css, for measuring names.
const MAP_FONT = 'ui-monospace, "SF Mono", Menlo, Consolas, monospace';
// How far above its area, in pixels on the screen, a package's name sits.
const PACKAGE_LIFT = 8;
// The size of a file's name on the screen, in pixels: small, but still readable.
const FILE_FONT = 9;
// The room between folders at zoom level 1, in pixels on the screen.
const FOLDER_GAP = 10;
// The share of a cell's radius that an arrow stops short of its middle: its edge.
const EDGE = Math.sqrt(3) / 2;
// In 2.5D, a raised cell is a piece standing on its printed cell, this share of its size.
const PIECE = 0.84;
// In 2.5D, the light comes from the far left: something at height z casts its shadow on the
// board this many times z toward the near right.
const LIGHT = { x: 0.35, y: 0.45 } as const;
// In 2.5D, how far the board reaches past its outermost cells, in cell radii.
const BOARD_MARGIN = 3.6;
// In 2.5D, how much each side of a piece is darker than its top, in points of lightness, from
// the side facing right round to the side facing left: lit from the far left.
const SIDE_SHADE = [12, 9, 6, 4] as const;
// In 2.5D, how high an arc rises above its chord, as a share of the chord's length; arcs
// between the same two cells rise one step more each.
const ARC_RISE = { first: 0.22, step: 0.08 } as const;

const keyOf = (c: Cell): string => `${c.q},${c.r}`;

function isHiddenByTags(box: Box, hidden: ReadonlySet<string>): boolean {
  return box.tags.length > 0 && box.tags.every((t) => hidden.has(t));
}

// Where a point of the board at height z is drawn, and at what scale: through a camera over
// the board's middle in 2.5D; flat, as it is, with height drawn straight up.
function seeingOf(
  layout: ReturnType<typeof layoutHex>,
  depth: boolean,
): (p: { x: number; y: number }, z?: number) => { x: number; y: number; s: number } {
  if (!depth) return (p, z = 0) => ({ x: p.x, y: p.y - z, s: 1 });
  const ms = [...layout.cells.values()].map((c) => centreOf(c));
  const y0 = Math.min(...ms.map((m) => m.y));
  const y1 = Math.max(...ms.map((m) => m.y));
  const x0 = Math.min(...ms.map((m) => m.x));
  const x1 = Math.max(...ms.map((m) => m.x));
  return cameraOf({
    x: (x0 + x1) / 2,
    y: (y0 + y1) / 2,
    halfDepth: Math.max(HEX.radius, (y1 - y0) / 2 + HEX.radius),
  });
}

// An edge the same whichever way it is drawn, rounded so the two cells on it agree.
const edgeKeyOf = (e: { x1: number; y1: number; x2: number; y2: number }) =>
  [`${e.x1.toFixed(1)},${e.y1.toFixed(1)}`, `${e.x2.toFixed(1)},${e.y2.toFixed(1)}`]
    .sort()
    .join(" ");

export function HexView({ map, selected, hiddenTags, showAllArrows, onSelect, depth }: Props) {
  const svgRef = useRef<SVGSVGElement>(null);
  const [transform, setTransform] = useState<ZoomTransform>(zoomIdentity);
  // The package (picked at level 0) or top-level entry (picked at level 1) that is selected; a
  // definition picked at level 2 is \`selected\`, in the address. Only one of the two is set.
  const [pickedGroup, setGroup] = useState<{ key: string; title: string } | undefined>(undefined);
  // A definition selected from elsewhere, such as the side panel, takes over from the group.
  const group = selected === undefined ? pickedGroup : undefined;
  const fitted = useRef(false);
  const hub = useMemo(() => findHub(map), [map]);
  // Cells come from the whole map, so hiding a tag moves nothing.
  const layout = useMemo(() => layoutHex(map, hub), [map, hub]);
  // Where a point of the board at height z is drawn, and at what scale: through the camera in
  // 2.5D; flat, as it is.
  const see = useMemo(() => seeingOf(layout, depth), [layout, depth]);
  const boxes = useMemo(
    () => map.boxes.filter((b) => layout.cells.has(b.name) && !isHiddenByTags(b, hiddenTags)),
    [map, layout, hiddenTags],
  );
  const shown = useMemo(() => new Set(boxes.map((b) => b.name)), [boxes]);

  const packages = useMemo(() => [...new Set(map.boxes.map((b) => b.package))], [map]);
  const hueOf = useMemo(
    () =>
      new Map(packages.map((p, i) => [p, Math.round((i * 360) / Math.max(1, packages.length))])),
    [packages],
  );

  // The names of the files and of the top-level entries of each package (its files and folders
  // under the folders all its files share, such as defs), with their widths on the screen. Each
  // file belongs to its top-level entry: itself, or the folder it is in.
  const labels = useMemo(() => {
    const byPackage = new Map<string, { id: string; path: string }[]>();
    for (const b of map.bands)
      byPackage.set(b.package, [
        ...(byPackage.get(b.package) ?? []),
        { id: b.id, path: b.file ?? b.title },
      ]);
    const context = document.createElement("canvas").getContext("2d");
    if (context !== null) context.font = `400 ${FILE_FONT}px ${MAP_FONT}`;
    const labelOf = (text: string) => ({
      text,
      width: context?.measureText(text).width ?? text.length * FILE_FONT * 0.62,
    });
    const files = new Map<string, { text: string; width: number }>();
    const tops = new Map<string, { text: string; width: number }>();
    const topOf = new Map<string, string>();
    for (const [pkg, list] of byPackage) {
      const names = fileNamesOf(list.map((f) => f.path));
      for (const f of list) {
        const text = names.get(f.path) ?? f.path;
        files.set(f.id, labelOf(text));
        const parts = text.split("/");
        const top = parts.length > 1 ? `${parts[0] ?? ""}/` : text;
        const key = `${pkg}\n${top}`;
        topOf.set(f.id, key);
        // A folder's key ends in a slash, apart from a file of the same name; its name does not.
        if (!tops.has(key)) tops.set(key, labelOf(top.replace(/\/$/, "")));
      }
    }
    return { files, tops, topOf };
  }, [map]);
  // The areas: the cells of each file and of each package, and their borders.
  const areas = useMemo(() => {
    const at = new Map<string, string>();
    for (const [n, c] of layout.cells) at.set(keyOf(c), n);
    const fileOf = (c: Cell) => {
      const n = at.get(keyOf(c));
      return n === undefined ? undefined : layout.owner.get(n)?.file;
    };
    const pkgOf = (c: Cell) => {
      const n = at.get(keyOf(c));
      return n === undefined ? undefined : layout.owner.get(n)?.pkg;
    };
    const cells = [...layout.cells.values()];
    const middles = (by: (n: string) => string | undefined) => {
      const sums = new Map<
        string,
        { x: number; y: number; n: number; xs: number[]; ys: number[] }
      >();
      for (const [n, c] of layout.cells) {
        const a = by(n);
        if (a === undefined) continue;
        const m = centreOf(c);
        const s = sums.get(a) ?? { x: 0, y: 0, n: 0, xs: [], ys: [] };
        s.x += m.x;
        s.y += m.y;
        s.n += 1;
        s.xs.push(m.x);
        s.ys.push(m.y);
        sums.set(a, s);
      }
      return new Map(
        [...sums].map(([a, s]) => [
          a,
          {
            x: s.x / s.n,
            y: s.y / s.n,
            width: Math.max(...s.xs) - Math.min(...s.xs) + HEX.radius * Math.sqrt(3),
            top: Math.min(...s.ys) - HEX.radius,
            bottom: Math.max(...s.ys) + HEX.radius,
            left: Math.min(...s.xs) - (HEX.radius * Math.sqrt(3)) / 2,
            right: Math.max(...s.xs) + (HEX.radius * Math.sqrt(3)) / 2,
            cells: s.n,
          },
        ]),
      );
    };
    const topOf = (c: Cell) => {
      const file = fileOf(c);
      return file === undefined ? undefined : labels.topOf.get(file);
    };
    const topBorders = bordersOf(cells, topOf);
    const onTopBorder = new Set(topBorders.map(edgeKeyOf));
    const fileBorders = bordersOf(cells, fileOf);
    return {
      fileBorders,
      // The borders between files of one top-level entry: inside a folder.
      folderFileBorders: fileBorders.filter((e) => !onTopBorder.has(edgeKeyOf(e))),
      // For each cell, the directions of its neighbours in another top-level entry of its package.
      apartFrom: new Map(
        cells.map((c) => [
          keyOf(c),
          new Set(
            neighboursOf(c).flatMap((n, d) =>
              topOf(n) !== undefined && topOf(n) !== topOf(c) && pkgOf(n) === pkgOf(c) ? [d] : [],
            ),
          ),
        ]),
      ),
      // Around each package's top-level entries: its files and folders under defs.
      topBorders,
      packageBorders: bordersOf(cells, pkgOf),
      files: middles((n) => layout.owner.get(n)?.file),
      tops: middles((n) => {
        const file = layout.owner.get(n)?.file;
        return file === undefined ? undefined : labels.topOf.get(file);
      }),
      packages: middles((n) => layout.owner.get(n)?.pkg),
    };
  }, [layout, labels]);

  // The width of each package's name on the screen, in the map's font (.map in styles.css).
  const nameWidths = useMemo(() => {
    const context = document.createElement("canvas").getContext("2d");
    if (context === null) return new Map<string, number>();
    context.font = `700 ${PLACE.package}px ${MAP_FONT}`;
    return new Map(packages.map((p) => [p, context.measureText(p).width]));
  }, [packages]);
  // The texture of the board, drawn once.
  const textures = useMemo(() => ({ grain: grainOf() }), []);
  // The size of the view, for placing the names: kept by an observer of the svg.
  const [view, setView] = useState({ width: 0, height: 0 });
  useEffect(() => {
    const svg = svgRef.current;
    if (svg === null) return undefined;
    const observer = new ResizeObserver(([entry]) => {
      if (entry) setView({ width: entry.contentRect.width, height: entry.contentRect.height });
    });
    observer.observe(svg);
    return () => observer.disconnect();
  }, []);

  // Pan and zoom, as on the map.
  useEffect(() => {
    const svg = svgRef.current;
    if (svg === null) return undefined;
    const behavior = zoom<SVGSVGElement, unknown>()
      .scaleExtent([0.05, 4])
      .filter((event: Event) => (event instanceof WheelEvent ? event.ctrlKey : true))
      .on("zoom", (event: { transform: ZoomTransform }) => setTransform(event.transform));
    select(svg).call(behavior).on("dblclick.zoom", null);
    const pan = (event: WheelEvent) => {
      if (event.ctrlKey) return;
      event.preventDefault();
      const unit = event.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : 1;
      const k = zoomTransform(svg).k;
      behavior.translateBy(select(svg), (-event.deltaX * unit) / k, (-event.deltaY * unit) / k);
    };
    svg.addEventListener("wheel", pan, { passive: false });
    // The map first shows whole, and zooms out a little past that at most.
    if (!fitted.current && layout.cells.size > 0) {
      fitted.current = true;
      // In 2.5D, the whole board shows; flat, every cell.
      const flat = [...layout.cells.values()].map((c) => centreOf(c));
      const margin = depth ? HEX.radius * BOARD_MARGIN : HEX.radius;
      const bx0 = Math.min(...flat.map((m) => m.x)) - margin;
      const bx1 = Math.max(...flat.map((m) => m.x)) + margin;
      const by0 = Math.min(...flat.map((m) => m.y)) - margin;
      const by1 = Math.max(...flat.map((m) => m.y)) + margin;
      const ms = depth
        ? [
            see({ x: bx0, y: by0 }),
            see({ x: bx1, y: by0 }),
            see({ x: bx1, y: by1 }),
            see({ x: bx0, y: by1 }),
          ]
        : flat.map((m) => see(m));
      const pad = depth ? 0 : HEX.radius;
      const x0 = Math.min(...ms.map((m) => m.x - pad * m.s));
      const x1 = Math.max(...ms.map((m) => m.x + pad * m.s));
      const y0 = Math.min(...ms.map((m) => m.y - pad * m.s));
      const y1 = Math.max(...ms.map((m) => m.y + pad * m.s));
      const { width, height } = svg.getBoundingClientRect();
      // Flat, room above the map for the names of the packages in its top row; in 2.5D the
      // board has room for them.
      const above = depth ? 0 : PLACE.package + 2 * PACKAGE_LIFT;
      const k = Math.min(2, (width - 40) / (x1 - x0), (height - 40 - above) / (y1 - y0));
      behavior.scaleExtent([k * 0.8, 4]);
      behavior.transform(
        select(svg),
        zoomIdentity
          .translate(width / 2 - ((x0 + x1) / 2) * k, (height + above) / 2 - ((y0 + y1) / 2) * k)
          .scale(k),
      );
    }
    return () => {
      svg.removeEventListener("wheel", pan);
      select(svg).on(".zoom", null);
    };
  }, [layout, see, depth]);

  const k = transform.k;
  // The zoom levels (see ZOOM_LEVELS):
  // 0, the whole map: no cell outlines, no names on cells, and the borders only around packages
  //   and their top-level entries in defs, each named;
  // 1, files: folders open into their files, with borders between files, each file named; still
  //   no cell outlines and no names on cells;
  // 2, cells: cells have outlines and show their names where they fit.
  const level = zoomLevelOf(k);
  // The layers: a cell shows its name where it fits; a file names itself in its middle once none
  // of its cells shows a name; a package once none of its files does.
  // Cells are drawn apart as one zooms in, leaving room between them for arrows.
  // At levels 0 and 1 cells touch; from level 2 they are drawn apart.
  const drawn = level < 2 ? HEX.radius : drawnRadiusOf(k);
  // At level 1 a cell pulls back from its neighbours in another top-level entry, so folders
  // and top-level files stand apart with room for arrows, while their own cells touch.
  const cornersAt = (c: Cell) =>
    level === 1
      ? insetCornersOf(c, (d) =>
          areas.apartFrom.get(keyOf(c))?.has(d) === true ? FOLDER_GAP / k / 2 : 0,
        )
      : cornersOf(c, HEX.radius, drawn);
  const cellRoom = { width: drawn * 1.5, height: drawn };
  // A name is at least its size on the screen; up close it grows with the map.
  const namePx = Math.max(PLACE.box, NAME_FONT * k);
  // A name too long for its cell at that size tries the least readable size before it goes.
  const cellName = new Map(
    boxes.map((b) => [
      b.name,
      level < 2
        ? undefined
        : (fitPlace(b.name, cellRoom, namePx, k) ?? fitPlace(b.name, cellRoom, PLACE.box, k)),
    ]),
  );
  const namedFiles = new Set(
    boxes.filter((b) => cellName.get(b.name) !== undefined).map((b) => b.band),
  );
  const sortReadable = isReadable(SORT_FONT, k);

  // The group of a definition at a level: at level 0 its package, at level 1 its top-level
  // entry, at level 2 itself.
  const groupAt = (n: string, at: number): string | undefined => {
    const own = layout.owner.get(n);
    if (own === undefined) return undefined;
    if (at === 0) return own.pkg;
    if (at === 1) return labels.topOf.get(own.file);
    return n;
  };
  const groupLevel = group === undefined ? 2 : group.key.includes("\n") ? 1 : 0;
  const picked = group?.key ?? selected;
  // A click on a cell picks its group at the level shown.
  const pick = (n: string) => {
    if (level === 2) {
      setGroup(undefined);
      onSelect(n);
      return;
    }
    const key = groupAt(n, level);
    if (key === undefined) return;
    setGroup(
      key === group?.key
        ? undefined
        : {
            key,
            title:
              level === 0 ? key : `${key.split("\n")[0] ?? ""} ${labels.tops.get(key)?.text ?? ""}`,
          },
    );
    onSelect(undefined);
  };
  const unpick = () => {
    setGroup(undefined);
    onSelect(undefined);
  };
  // The arrows drawn. With a group picked, one arrow for each other group it links to or that
  // links to it, between the groups' middles, read as the number of links it stands for.
  const arrows: { name: string; from: string; to: string; reads?: string }[] = [];
  if (group === undefined)
    arrows.push(
      ...map.arrows.filter(
        (a) =>
          a.from !== a.to &&
          shown.has(a.from) &&
          shown.has(a.to) &&
          (showAllArrows || a.from === selected || a.to === selected),
      ),
    );
  else {
    const count = new Map<string, number>();
    for (const a of map.arrows) {
      if (!shown.has(a.from) || !shown.has(a.to)) continue;
      const from = groupAt(a.from, groupLevel);
      const to = groupAt(a.to, groupLevel);
      if (from === undefined || to === undefined || from === to) continue;
      if (from !== group.key && to !== group.key) continue;
      const pair = `${from}\t${to}`;
      count.set(pair, (count.get(pair) ?? 0) + 1);
    }
    for (const [pair, n] of count) {
      const [from = "", to = ""] = pair.split("\t");
      arrows.push({ name: pair, from, to, reads: `${n} link${n === 1 ? "" : "s"}` });
    }
  }
  // The cells, or groups, the picked one links to (its outgoing arrows) and those that link to
  // it (its incoming ones), each drawn in its own colour.
  const targets = new Set(arrows.filter((a) => a.from === picked).map((a) => a.to));
  const sources = new Set(arrows.filter((a) => a.to === picked).map((a) => a.from));
  const directionOf = (a: { from: string; to: string }): "out" | "in" | "plain" =>
    picked === undefined ? "plain" : a.from === picked ? "out" : a.to === picked ? "in" : "plain";
  // In 2.5D, the cells that stand raised: the selected one and the ends of the arrows drawn,
  // each as high as its number of links calls for.
  const linkCount = new Map<string, number>();
  for (const a of map.arrows)
    if (a.from !== a.to)
      for (const n of [a.from, a.to]) linkCount.set(n, (linkCount.get(n) ?? 0) + 1);
  const mostLinks = Math.max(0, ...linkCount.values());
  const raised = new Map<string, number>();
  if (depth)
    for (const n of [
      ...(selected !== undefined ? [selected] : []),
      ...arrows.flatMap((a) => [a.from, a.to]),
    ])
      if (shown.has(n)) raised.set(n, liftOf(linkCount.get(n) ?? 0, mostLinks, drawn));
  // Every tile's top: its thickness, and on a raised cell its lift.
  const liftAt = (n: string): number => raised.get(n) ?? 0;
  const piece = drawn * PIECE;

  // The cells on the screen, and the frame of each package's area there.
  const onScreen = [...layout.cells].map(([n, c]) => {
    const m = see(centreOf(c), liftAt(n));
    return {
      pkg: layout.owner.get(n)?.pkg ?? "",
      x: transform.applyX(m.x),
      y: transform.applyY(m.y),
      r: drawn * m.s * k,
    };
  });
  const frames = new Map<string, { left: number; right: number; top: number; bottom: number }>();
  for (const c of onScreen) {
    const f = frames.get(c.pkg);
    frames.set(c.pkg, {
      left: Math.min(f?.left ?? Infinity, c.x - c.r),
      right: Math.max(f?.right ?? -Infinity, c.x + c.r),
      top: Math.min(f?.top ?? Infinity, c.y - c.r),
      bottom: Math.max(f?.bottom ?? -Infinity, c.y + c.r),
    });
  }
  // The names of the packages, placed on the screen for this zoom.
  const names = placeNames(
    [...frames].map(([pkg, area]) => ({
      pkg,
      width: nameWidths.get(pkg) ?? pkg.length * PLACE.package * 0.62,
      height: PLACE.package,
      area,
    })),
    onScreen,
    view,
    PACKAGE_LIFT,
  );

  // A file whose cells show no names names itself, small, in its area: always so at the widest
  // zoom. Bigger files go first; no file's name covers another's, or a package's name.
  const taken = [...names].map(([pkg, at]) => {
    const w = nameWidths.get(pkg) ?? pkg.length * PLACE.package * 0.62;
    return {
      left: at.x - w / 2 - 4,
      right: at.x + w / 2 + 4,
      top: at.y - PLACE.package / 2 - 2,
      bottom: at.y + PLACE.package / 2 + 2,
    };
  });
  // At the widest zoom each package names its top-level entries; once a folder's area is wide
  // enough on the screen, it names its files instead.
  const membersOf = new Map<string, string[]>();
  for (const id of areas.files.keys()) {
    const top = labels.topOf.get(id);
    if (top !== undefined) membersOf.set(top, [...(membersOf.get(top) ?? []), id]);
  }
  const toPlace: { key: string; text: string; width: number; at: { x: number; y: number } }[] = [];
  for (const [top, a] of [...areas.tops].sort(([, x], [, y]) => y.cells - x.cells)) {
    const members = membersOf.get(top) ?? [];
    const m = see(a);
    const split = level > 0 && members.length > 1;
    if (split)
      for (const id of members) {
        const f = areas.files.get(id);
        const label = labels.files.get(id);
        if (f === undefined || label === undefined || namedFiles.has(id)) continue;
        toPlace.push({ key: id, ...label, at: see(f) });
      }
    else if (!members.some((id) => namedFiles.has(id))) {
      const label = labels.tops.get(top);
      if (label !== undefined) toPlace.push({ key: top, ...label, at: m });
    }
  }
  const placeText = new Map(toPlace.map((l) => [l.key, l.text]));
  const placeWidth = new Map(toPlace.map((l) => [l.key, l.width]));
  const fileNames = placeLabels(
    toPlace.map((l) => ({
      key: l.key,
      width: l.width,
      height: FILE_FONT,
      x: transform.applyX(l.at.x),
      y: transform.applyY(l.at.y),
    })),
    taken,
    view,
  );

  const pointsOf = (ps: readonly { x: number; y: number }[]) =>
    ps.map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`).join(" ");
  const classesOf = (b: Box) =>
    [
      "of-hex",
      `sort-${b.sort}`,
      b.name === selected ? "selected" : "",
      targets.has(b.name) ? "related target" : "",
      sources.has(b.name) ? "related source" : "",
      raised.has(b.name) ? "raised" : "",
    ].join(" ");
  const nameView = (b: Box, m: { x: number; y: number; s: number }) => {
    const name = cellName.get(b.name);
    if (name === undefined) return null;
    return (
      <>
        <text
          className="of-hex-name"
          x={m.x}
          y={m.y + (name.font * 0.35 - (sortReadable ? SORT_FONT * 0.6 : 0)) * m.s}
          fontSize={name.font * m.s}
          textAnchor="middle"
        >
          {name.text}
        </text>
        {sortReadable && (
          <text
            className="of-hex-sort"
            x={m.x}
            y={m.y + (name.font * 0.35 + SORT_FONT * 1.1) * m.s}
            fontSize={SORT_FONT * m.s}
            textAnchor="middle"
          >
            {sortLabel(b).toUpperCase()}
          </text>
        )}
      </>
    );
  };
  // A cell as printed on the board; in flat mode, every cell. Its name shows here unless a
  // piece stands on it.
  const highlighted = (b: Box) => b.name === selected || targets.has(b.name) || sources.has(b.name);
  const cellView = (b: Box) => {
    const c = layout.cells.get(b.name);
    if (c === undefined) return null;
    const hue = hueOf.get(b.package) ?? 0;
    const corners = cornersAt(c).map((p) => see(p));
    const onIt = raised.has(b.name);
    return (
      <g
        key={b.name}
        className={onIt ? "of-hex printed" : classesOf(b)}
        data-name={b.name}
        data-package={b.package}
        data-file={b.file}
        onClick={() => pick(b.name)}
      >
        <title>{`${b.name} — ${sortLabel(b)} in ${b.file}, ${b.package}`}</title>
        <polygon
          points={pointsOf(corners)}
          style={((fill) =>
            // At level 0 a cell has no outline: its edge is its own colour, so an area is solid.
            level < 2 && !highlighted(b) ? { fill, stroke: fill } : { fill })(
            `light-dark(hsl(${hue} 40% 90%), hsl(${hue} 22% 21%))`,
          )}
        />
        {depth && <polygon className="of-hex-grain" points={pointsOf(corners)} />}
        {!onIt && nameView(b, see(centreOf(c)))}
      </g>
    );
  };
  // In 2.5D, a piece standing on its cell: its sides, shaded by the light, its top with a sheen,
  // and its name on top.
  const pieceView = (b: Box) => {
    const c = layout.cells.get(b.name);
    if (c === undefined) return null;
    const h = liftAt(b.name);
    const hue = hueOf.get(b.package) ?? 0;
    const flat = cornersOf(c, HEX.radius, piece);
    const top = flat.map((p) => see(p, h));
    const base = flat.map((p) => see(p));
    const tone = (shade: number) =>
      `light-dark(hsl(${hue} 34% ${88 - shade * 2.6}%), hsl(${hue} 30% ${26 - shade}%))`;
    return (
      <g
        key={b.name}
        className={classesOf(b)}
        data-name={b.name}
        data-package={b.package}
        data-file={b.file}
        onClick={() => pick(b.name)}
      >
        <title>{`${b.name} — ${sortLabel(b)} in ${b.file}, ${b.package}`}</title>
        {SIDE_SHADE.map((shade, e) => {
          const i = e + 1;
          const j = e + 2;
          const quad = [top[i], top[j], base[j], base[i]].filter((p) => p !== undefined);
          return (
            <polygon
              key={i}
              className="of-hex-side"
              points={pointsOf(quad)}
              style={{ fill: tone(shade) }}
            />
          );
        })}
        <polygon points={pointsOf(top)} style={{ fill: tone(0) }} />
        <polygon className="of-hex-sheen" points={pointsOf(top)} />
        {nameView(b, see(centreOf(c), h))}
      </g>
    );
  };
  // In 2.5D, the shadow a piece casts on the board, toward the near right.
  const pieceShadow = (b: Box) => {
    const c = layout.cells.get(b.name);
    if (c === undefined) return null;
    const h = liftAt(b.name);
    const corners = cornersOf(c, HEX.radius, piece).map((p) =>
      see({ x: p.x + h * LIGHT.x, y: p.y + h * LIGHT.y }),
    );
    return <polygon key={b.name} points={pointsOf(corners)} />;
  };
  // In 2.5D, the board: a mat under all the cells, with room around them.
  const board = (() => {
    if (!depth || layout.cells.size === 0) return undefined;
    const ms = [...layout.cells.values()].map((c) => centreOf(c));
    const margin = HEX.radius * BOARD_MARGIN;
    const x0 = Math.min(...ms.map((m) => m.x)) - margin;
    const x1 = Math.max(...ms.map((m) => m.x)) + margin;
    const y0 = Math.min(...ms.map((m) => m.y)) - margin;
    const y1 = Math.max(...ms.map((m) => m.y)) + margin;
    const corners = [
      { x: x0, y: y0 },
      { x: x1, y: y0 },
      { x: x1, y: y1 },
      { x: x0, y: y1 },
    ];
    const lift = HEX.radius * 0.5;
    return {
      mat: pointsOf(corners.map((p) => see(p))),
      shadow: pointsOf(
        corners.map((p) => see({ x: p.x + lift * LIGHT.x, y: p.y + lift * LIGHT.y })),
      ),
    };
  })();
  const cellAt = new Map([...layout.cells].map(([n, c]) => [keyOf(c), n]));
  // The middle of a cell, or of a group's area.
  const centreAt = (n: string) => {
    const c = layout.cells.get(n);
    if (c !== undefined) return centreOf(c);
    const a = areas.tops.get(n) ?? areas.packages.get(n);
    return a === undefined ? undefined : { x: a.x, y: a.y };
  };
  // The outlines of the picked group and of the groups it links with.
  const groupOutlines =
    group === undefined
      ? []
      : (
          [
            ["selected", new Set([group.key])],
            ["target", targets],
            ["source", sources],
          ] as const
        ).map(([role, keys]) => ({
          role,
          edges: bordersOf(layout.cells.values(), (c) => {
            const n = cellAt.get(keyOf(c));
            const key = n === undefined ? undefined : groupAt(n, groupLevel);
            return key !== undefined && keys.has(key) ? key : undefined;
          }),
        }));
  // Tiles go farther ones first, so nearer ones hide their sides; raised cells go over the
  // board and its borders.
  const byDepth = (a: Box, b: Box) => (centreAt(a.name)?.y ?? 0) - (centreAt(b.name)?.y ?? 0);
  const raisedBoxes = boxes.filter((b) => raised.has(b.name)).sort(byDepth);
  // Every cell is printed on the board; a raised one has a piece on it too.
  const flatBoxes = [...boxes].sort(byDepth);
  const pairCount = new Map<string, number>();

  return (
    <svg
      ref={svgRef}
      className={`map hex-map level-${level}${depth ? " depth" : ""}`}
      onClick={(e) => {
        if (e.target === svgRef.current) unpick();
      }}
    >
      {map.css !== undefined && <style>{map.css}</style>}
      <defs>
        {depth && (
          <>
            <pattern id="of-grain" patternUnits="userSpaceOnUse" width={160} height={160}>
              <image href={textures.grain} width={160} height={160} />
            </pattern>
            <linearGradient id="of-sheen" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0" stopColor="#fff" stopOpacity="0.22" />
              <stop offset="0.45" stopColor="#fff" stopOpacity="0" />
              <stop offset="1" stopColor="#000" stopOpacity="0.22" />
            </linearGradient>
            <filter id="of-soft" x="-50%" y="-50%" width="200%" height="200%">
              <feGaussianBlur stdDeviation={HEX.radius * 0.09} />
            </filter>
            <filter id="of-blur-board" x="-20%" y="-20%" width="140%" height="140%">
              <feGaussianBlur stdDeviation={HEX.radius * 0.6} />
            </filter>
          </>
        )}
        {(["plain", "out", "in"] as const).map((d) => (
          <marker
            key={d}
            id={`of-hex-head-${d}`}
            className={`of-hex-head ${d}`}
            viewBox="0 0 10 10"
            refX="9"
            refY="5"
            markerWidth="7"
            markerHeight="7"
            orient="auto"
          >
            <path d="M0,0 L10,5 L0,10 z" className="of-head" />
          </marker>
        ))}
      </defs>
      <g transform={transform.toString()}>
        {board !== undefined && (
          <>
            <polygon
              className="of-board-shadow"
              points={board.shadow}
              filter="url(#of-blur-board)"
            />
            <polygon className="of-board" points={board.mat} onClick={unpick} />
            <polygon className="of-board-grain" points={board.mat} />
          </>
        )}
        {flatBoxes.map(cellView)}
        <g className="of-hex-borders file">
          {(level === 0
            ? areas.topBorders
            : level === 1
              ? areas.folderFileBorders
              : areas.fileBorders
          ).map((e, i) => {
            const a = see({ x: e.x1, y: e.y1 });
            const b = see({ x: e.x2, y: e.y2 });
            return <line key={i} x1={a.x} y1={a.y} x2={b.x} y2={b.y} />;
          })}
        </g>
        <g className="of-hex-borders package">
          {areas.packageBorders.map((e, i) => {
            const a = see({ x: e.x1, y: e.y1 });
            const b = see({ x: e.x2, y: e.y2 });
            return <line key={i} x1={a.x} y1={a.y} x2={b.x} y2={b.y} />;
          })}
        </g>
        {groupOutlines.map(({ role, edges }) => (
          <g key={role} className={`of-hex-group ${role}`}>
            {edges.map((e, i) => {
              const a = see({ x: e.x1, y: e.y1 });
              const b = see({ x: e.x2, y: e.y2 });
              return <line key={i} x1={a.x} y1={a.y} x2={b.x} y2={b.y} />;
            })}
          </g>
        ))}
        {depth && (
          <g className="of-shadows" filter="url(#of-soft)">
            {raisedBoxes.map(pieceShadow)}
          </g>
        )}
        {depth && (
          <g className="of-arc-shadows" filter="url(#of-soft)">
            {arrows.map((a) => {
              const P0 = centreAt(a.from);
              const Q0 = centreAt(a.to);
              if (!P0 || !Q0) return null;
              const d = arcPointsOf(
                P0,
                Q0,
                liftAt(a.from),
                liftAt(a.to),
                ARC_RISE.first,
                piece * EDGE * 0.8,
              )
                .map(({ p, z }, i) => {
                  const s = see({ x: p.x + z * LIGHT.x, y: p.y + z * LIGHT.y });
                  return `${i === 0 ? "M" : "L"}${s.x.toFixed(1)},${s.y.toFixed(1)}`;
                })
                .join(" ");
              return <path key={a.name} d={d} style={{ strokeWidth: (ARROW_WIDTH * 1.5) / k }} />;
            })}
          </g>
        )}
        {depth ? raisedBoxes.map(pieceView) : raisedBoxes.map(cellView)}
        {arrows.map((a) => {
          const P0 = centreAt(a.from);
          const Q0 = centreAt(a.to);
          if (!P0 || !Q0) return null;
          if (depth) {
            const pair = a.from < a.to ? `${a.from}\n${a.to}` : `${a.to}\n${a.from}`;
            const nth = pairCount.get(pair) ?? 0;
            pairCount.set(pair, nth + 1);
            const d = arcPointsOf(
              P0,
              Q0,
              liftAt(a.from),
              liftAt(a.to),
              ARC_RISE.first + ARC_RISE.step * nth,
              piece * EDGE * 0.8,
            )
              .map(({ p, z }, i) => {
                const s = see(p, z);
                return `${i === 0 ? "M" : "L"}${s.x.toFixed(1)},${s.y.toFixed(1)}`;
              })
              .join(" ");
            return (
              <g key={a.name} className={`of-arrow ${directionOf(a)}`} data-name={a.name}>
                <title>{a.reads ?? a.name}</title>
                <path
                  d={d}
                  style={{ strokeWidth: ARROW_WIDTH / k }}
                  markerEnd={`url(#of-hex-head-${directionOf(a)})`}
                />
              </g>
            );
          }
          const P = P0;
          const Q = Q0;
          const d = Math.hypot(Q.x - P.x, Q.y - P.y);
          const cut = (drawn * EDGE) / d;
          const x1 = P.x + (Q.x - P.x) * cut;
          const y1 = P.y + (Q.y - P.y) * cut;
          const x2 = Q.x - (Q.x - P.x) * cut;
          const y2 = Q.y - (Q.y - P.y) * cut;
          return (
            <g key={a.name} className={`of-arrow ${directionOf(a)}`} data-name={a.name}>
              <title>{a.reads ?? a.name}</title>
              <line
                x1={x1}
                y1={y1}
                x2={x2}
                y2={y2}
                strokeWidth={ARROW_WIDTH / k}
                markerEnd={`url(#of-hex-head-${directionOf(a)})`}
              />
            </g>
          );
        })}
      </g>
      <text className="of-hex-level" x={view.width - 12} y={view.height - 12} textAnchor="end">
        zoom level {level}
      </text>
      {((title) =>
        title !== undefined && (
          <g className="of-hex-key" transform={`translate(12, ${view.height - 14})`}>
            <rect x={-8} y={-34} width={(title.length + 26) * 7.4 + 16} height={44} rx={6} />
            <text className="out" x={0} y={-18}>
              → outgoing: what {title} links to
            </text>
            <text className="in" x={0} y={0}>
              ← incoming: what links to {title}
            </text>
          </g>
        ))(group?.title ?? selected)}
      {/* A file's name sits on a dark pill, so it reads over borders and cells alike. */}
      {[...fileNames].map(([id, at]) => {
        const w = (placeWidth.get(id) ?? 0) + 8;
        return (
          <g key={id} className="of-hex-file">
            <rect
              x={at.x - w / 2}
              y={at.y - FILE_FONT / 2 - 2}
              width={w}
              height={FILE_FONT + 4}
              rx={3}
            />
            <text x={at.x} y={at.y + FILE_FONT * 0.35} fontSize={FILE_FONT} textAnchor="middle">
              {placeText.get(id)}
            </text>
          </g>
        );
      })}
      {/* Every package shows its whole name, at the same size on the screen at every zoom,
          above its area where that is clear and on the screen; never over another package or
          another name. See placeNames. */}
      {[...names].map(([pkg, at]) => (
        <text
          key={pkg}
          className="of-place of-hex-package"
          x={at.x}
          y={at.y + PLACE.package * 0.35}
          fontSize={PLACE.package}
          textAnchor="middle"
        >
          {pkg}
        </text>
      ))}
    </svg>
  );
}
