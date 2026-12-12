// A prototype of the map on hexagons, laid out by hex.ts: each definition is a cell, each file an
// area of cells inside its package's area. It draws in layers by zoom, as the map does: names of
// cells where they fit, and further out the names of files, then of packages. Click a cell to
// select its definition and draw its arrows. Scrolling and dragging the background pan, a pinch
// (or a wheel with Ctrl held) zooms. Nothing is pinned or dragged here yet.
//
// It has two modes. Flat: the board seen from straight above, arrows as straight lines. 2.5D:
// the board tilted away from the viewer; the selected cell and the cells at the other ends of
// the arrows drawn stand raised, each by its number of links, and arrows are arcs from the top
// of one raised cell to the top of another.
import { select } from "d3-selection";
import { zoom, zoomIdentity, zoomTransform, type ZoomTransform } from "d3-zoom";
import { useEffect, useMemo, useRef, useState } from "react";

import {
  arcOf,
  bordersOf,
  centreOf,
  cornersOf,
  drawnRadiusOf,
  HEX,
  layoutHex,
  liftOf,
  placeNames,
  type Cell,
} from "./hex";
import { fitPlace, isReadable, PLACE } from "./layers";
import { sortLabel, type Box, type MapData } from "./layout";
import { findHub } from "./summary";

type Props = {
  readonly map: MapData;
  readonly selected: string | undefined;
  readonly hiddenTags: ReadonlySet<string>;
  readonly showAllArrows: boolean;
  readonly onSelect: (name: string | undefined) => void;
  /** Draw in 2.5D: tilted, with raised cells and arcs; else flat */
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
// How wide, in pixels on the screen, a file's area must be before it shows its name.
const FILE_NAMES_FROM = 220;
// The share of a cell's radius that an arrow stops short of its middle: its edge.
const EDGE = Math.sqrt(3) / 2;
// In 2.5D, how much the board's depth shrinks on the screen: the tilt away from the viewer.
const TILT = 0.62;
// In 2.5D, how high an arc rises above its chord, as a share of the chord's length; arcs
// between the same two cells rise one step more each.
const ARC_RISE = { first: 0.22, step: 0.08 } as const;

const keyOf = (c: Cell): string => `${c.q},${c.r}`;

function isHiddenByTags(box: Box, hidden: ReadonlySet<string>): boolean {
  return box.tags.length > 0 && box.tags.every((t) => hidden.has(t));
}

export function HexView({ map, selected, hiddenTags, showAllArrows, onSelect, depth }: Props) {
  // A point of the board at height z, on the map's plane: flat is the identity.
  const tilt = depth ? TILT : 1;
  const proj = (p: { x: number; y: number }, z = 0) => ({ x: p.x, y: p.y * tilt - z });
  const svgRef = useRef<SVGSVGElement>(null);
  const [transform, setTransform] = useState<ZoomTransform>(zoomIdentity);
  const fitted = useRef(false);
  const hub = useMemo(() => findHub(map), [map]);
  // Cells come from the whole map, so hiding a tag moves nothing.
  const layout = useMemo(() => layoutHex(map, hub), [map, hub]);
  const boxes = useMemo(
    () => map.boxes.filter((b) => layout.cells.has(b.name) && !isHiddenByTags(b, hiddenTags)),
    [map, layout, hiddenTags],
  );
  const shown = useMemo(() => new Set(boxes.map((b) => b.name)), [boxes]);
  const fileTitle = useMemo(
    () => new Map(map.bands.map((b) => [b.id, b.group ?? b.file ?? b.title])),
    [map],
  );
  const packages = useMemo(() => [...new Set(map.boxes.map((b) => b.package))], [map]);
  const hueOf = useMemo(
    () =>
      new Map(packages.map((p, i) => [p, Math.round((i * 360) / Math.max(1, packages.length))])),
    [packages],
  );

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
    return {
      fileBorders: bordersOf(cells, fileOf),
      packageBorders: bordersOf(cells, pkgOf),
      files: middles((n) => layout.owner.get(n)?.file),
      packages: middles((n) => layout.owner.get(n)?.pkg),
    };
  }, [layout]);

  // The width of each package's name on the screen, in the map's font (.map in styles.css).
  const nameWidths = useMemo(() => {
    const context = document.createElement("canvas").getContext("2d");
    if (context === null) return new Map<string, number>();
    context.font = `700 ${PLACE.package}px ${MAP_FONT}`;
    return new Map(packages.map((p) => [p, context.measureText(p).width]));
  }, [packages]);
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
      const ms = [...layout.cells.values()].map((c) => centreOf(c));
      const x0 = Math.min(...ms.map((m) => m.x)) - HEX.radius;
      const x1 = Math.max(...ms.map((m) => m.x)) + HEX.radius;
      const y0 = (Math.min(...ms.map((m) => m.y)) - HEX.radius) * (depth ? TILT : 1);
      const y1 = (Math.max(...ms.map((m) => m.y)) + HEX.radius) * (depth ? TILT : 1);
      const { width, height } = svg.getBoundingClientRect();
      const k = Math.min(2, (width - 40) / (x1 - x0), (height - 40) / (y1 - y0));
      behavior.scaleExtent([k * 0.8, 4]);
      behavior.transform(
        select(svg),
        zoomIdentity
          .translate(width / 2 - ((x0 + x1) / 2) * k, height / 2 - ((y0 + y1) / 2) * k)
          .scale(k),
      );
    }
    return () => {
      svg.removeEventListener("wheel", pan);
      select(svg).on(".zoom", null);
    };
  }, [layout, depth]);

  const k = transform.k;
  // The layers: a cell shows its name where it fits; a file names itself in its middle once none
  // of its cells shows a name; a package once none of its files does.
  // Cells are drawn apart as one zooms in, leaving room between them for arrows.
  const drawn = drawnRadiusOf(k);
  const cellRoom = { width: drawn * 1.5, height: drawn };
  // A name is at least its size on the screen; up close it grows with the map.
  const namePx = Math.max(PLACE.box, NAME_FONT * k);
  // A name too long for its cell at that size tries the least readable size before it goes.
  const cellName = new Map(
    boxes.map((b) => [
      b.name,
      fitPlace(b.name, cellRoom, namePx, k) ?? fitPlace(b.name, cellRoom, PLACE.box, k),
    ]),
  );
  const namedFiles = new Set(
    boxes.filter((b) => cellName.get(b.name) !== undefined).map((b) => b.band),
  );
  // A file names itself, by its short name, only once its area is wide enough on the screen;
  // until then its package does, as a map names a country before its regions.
  const fileName = new Map(
    [...areas.files].map(([id, a]) => {
      const title = fileTitle.get(id) ?? id;
      const short = (title.split("/").pop() ?? title).replace(/\.of\.ya?ml$/, "");
      return [
        id,
        namedFiles.has(id) || a.width * k < FILE_NAMES_FROM
          ? undefined
          : fitPlace(short, { width: a.width, height: a.width }, PLACE.band, k),
      ];
    }),
  );
  const sortReadable = isReadable(SORT_FONT, k);

  const arrows = map.arrows.filter(
    (a) =>
      a.from !== a.to &&
      shown.has(a.from) &&
      shown.has(a.to) &&
      (showAllArrows || a.from === selected || a.to === selected),
  );
  const related = new Set(
    selected === undefined
      ? []
      : map.arrows.flatMap((a) =>
          a.from === selected ? [a.to] : a.to === selected ? [a.from] : [],
        ),
  );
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
  const liftAt = (n: string): number => raised.get(n) ?? 0;

  // The names of the packages, placed on the screen for this zoom.
  const names = placeNames(
    [...areas.packages].map(([pkg, a]) => ({
      pkg,
      width: nameWidths.get(pkg) ?? pkg.length * PLACE.package * 0.62,
      height: PLACE.package,
      area: {
        left: transform.applyX(a.left),
        right: transform.applyX(a.right),
        top: transform.applyY(a.top * tilt),
        bottom: transform.applyY(a.bottom * tilt),
      },
    })),
    [...layout.cells].map(([n, c]) => {
      const m = proj(centreOf(c), liftAt(n));
      return {
        pkg: layout.owner.get(n)?.pkg ?? "",
        x: transform.applyX(m.x),
        y: transform.applyY(m.y),
        r: drawn * k,
      };
    }),
    view,
    PACKAGE_LIFT,
  );

  const pointsOf = (ps: readonly { x: number; y: number }[]) =>
    ps.map((p) => `${p.x},${p.y}`).join(" ");
  // One cell: in 2.5D a raised one shows its side below its top.
  const cellView = (b: Box) => {
    const c = layout.cells.get(b.name);
    if (c === undefined) return null;
    const h = liftAt(b.name);
    const m = proj(centreOf(c), h);
    const name = cellName.get(b.name);
    const hue = hueOf.get(b.package) ?? 0;
    const flat = cornersOf(c, HEX.radius, drawn);
    const top = flat.map((p) => proj(p, h));
    const base = flat.map((p) => proj(p));
    const classes = [
      "of-hex",
      `sort-${b.sort}`,
      b.name === selected ? "selected" : "",
      related.has(b.name) ? "related" : "",
      h > 0 ? "raised" : "",
    ].join(" ");
    return (
      <g
        key={b.name}
        className={classes}
        data-name={b.name}
        data-package={b.package}
        data-file={b.file}
        onClick={() => onSelect(b.name)}
      >
        <title>{`${b.name} — ${sortLabel(b)} in ${b.file}, ${b.package}`}</title>
        {h > 0 && (
          <polygon
            className="of-hex-side"
            points={pointsOf([...top.slice(1, 6), ...base.slice(1, 6).reverse()])}
            style={{
              fill: `light-dark(hsl(${hue} 30% 62%), hsl(${hue} 28% 13%))`,
            }}
          />
        )}
        <polygon
          points={pointsOf(top)}
          style={{ fill: `light-dark(hsl(${hue} 40% 90%), hsl(${hue} 22% 21%))` }}
        />
        {name !== undefined && (
          <text
            className="of-hex-name"
            x={m.x}
            y={m.y + name.font * 0.35 - (sortReadable ? SORT_FONT * 0.6 : 0)}
            fontSize={name.font}
            textAnchor="middle"
          >
            {name.text}
          </text>
        )}
        {name !== undefined && sortReadable && (
          <text
            className="of-hex-sort"
            x={m.x}
            y={m.y + name.font * 0.35 + SORT_FONT * 1.1}
            fontSize={SORT_FONT}
            textAnchor="middle"
          >
            {sortLabel(b).toUpperCase()}
          </text>
        )}
      </g>
    );
  };
  const centreAt = (n: string) => {
    const c = layout.cells.get(n);
    return c === undefined ? undefined : centreOf(c);
  };
  // Raised cells go over the board, the farther ones first, so nearer ones hide them.
  const raisedBoxes = boxes
    .filter((b) => raised.has(b.name))
    .sort((a, b) => (centreAt(a.name)?.y ?? 0) - (centreAt(b.name)?.y ?? 0));
  const flatBoxes = boxes.filter((b) => !raised.has(b.name));
  const pairCount = new Map<string, number>();

  return (
    <svg
      ref={svgRef}
      className={depth ? "map hex-map depth" : "map hex-map"}
      onClick={(e) => {
        if (e.target === svgRef.current) onSelect(undefined);
      }}
    >
      {map.css !== undefined && <style>{map.css}</style>}
      <defs>
        <marker
          id="of-hex-head"
          viewBox="0 0 10 10"
          refX="9"
          refY="5"
          markerWidth="7"
          markerHeight="7"
          orient="auto"
        >
          <path d="M0,0 L10,5 L0,10 z" className="of-head" />
        </marker>
      </defs>
      <g transform={transform.toString()}>
        {flatBoxes.map(cellView)}
        <g className="of-hex-borders file">
          {areas.fileBorders.map((e, i) => {
            const a = proj({ x: e.x1, y: e.y1 });
            const b = proj({ x: e.x2, y: e.y2 });
            return <line key={i} x1={a.x} y1={a.y} x2={b.x} y2={b.y} />;
          })}
        </g>
        <g className="of-hex-borders package">
          {areas.packageBorders.map((e, i) => {
            const a = proj({ x: e.x1, y: e.y1 });
            const b = proj({ x: e.x2, y: e.y2 });
            return <line key={i} x1={a.x} y1={a.y} x2={b.x} y2={b.y} />;
          })}
        </g>
        {raisedBoxes.map(cellView)}
        {arrows.map((a) => {
          const P0 = centreAt(a.from);
          const Q0 = centreAt(a.to);
          if (!P0 || !Q0) return null;
          if (depth) {
            const pair = a.from < a.to ? `${a.from}\n${a.to}` : `${a.to}\n${a.from}`;
            const nth = pairCount.get(pair) ?? 0;
            pairCount.set(pair, nth + 1);
            const d = arcOf(
              proj(P0, liftAt(a.from)),
              proj(Q0, liftAt(a.to)),
              drawn * EDGE * 0.8,
              drawn * EDGE * 0.8,
              ARC_RISE.first + ARC_RISE.step * nth,
            );
            return (
              <g key={a.name} className="of-arrow" data-name={a.name}>
                <title>{a.reads ?? a.name}</title>
                <path
                  d={d}
                  style={{ strokeWidth: ARROW_WIDTH / k }}
                  markerEnd="url(#of-hex-head)"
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
            <g key={a.name} className="of-arrow" data-name={a.name}>
              <title>{a.reads ?? a.name}</title>
              <line
                x1={x1}
                y1={y1}
                x2={x2}
                y2={y2}
                strokeWidth={ARROW_WIDTH / k}
                markerEnd="url(#of-hex-head)"
              />
            </g>
          );
        })}
        {[...areas.files].map(([id, a]) => {
          const name = fileName.get(id);
          if (name === undefined) return null;
          const at = proj(a);
          return (
            <text
              key={id}
              className="of-place"
              x={at.x}
              y={at.y + name.font * 0.35}
              fontSize={name.font}
              textAnchor="middle"
            >
              {name.text}
            </text>
          );
        })}
      </g>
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
