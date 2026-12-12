// The map: packages, bands and boxes drawn in SVG, laid out by layout.ts, with the arrows of the
// selected box routed by route.ts. Scrolling and dragging the background pan, a pinch (or a wheel
// with Ctrl held) zooms; a double click on a box zooms in on it; dragging a box, a band or a
// package by its title pins it where it is dropped.
import { select } from "d3-selection";
import { zoom, zoomIdentity, zoomTransform, type ZoomBehavior, type ZoomTransform } from "d3-zoom";
import { useEffect, useMemo, useRef, useState } from "react";

import {
  BAND,
  BOX,
  bandOrigin,
  layoutMap,
  PACKAGE,
  rowNote,
  sortLabel,
  visibleRows,
  type Box,
  type MapData,
  type Rect,
} from "./layout";
import { Markdown } from "../markdown";
import { bodyOf, fitName, fitPlace, isReadable, PLACE } from "./layers";
import { LABEL, routeArrows } from "./route";
import { findHub, summarizeArrows } from "./summary";

type Props = {
  readonly map: MapData;
  readonly selected: string | undefined;
  readonly hiddenTags: ReadonlySet<string>;
  readonly showAllArrows: boolean;
  readonly onSelect: (name: string | undefined) => void;
  /** A box dropped somewhere new: its position from the origin of its band */
  readonly onPin: (name: string, at: { x: number; y: number }) => void;
  /** The packages drawn closed, as a card with their README */
  readonly closed: ReadonlySet<string>;
  /** A click on the title of a package: open it, or close it */
  readonly onTogglePackage: (name: string) => void;
  /** A click on an arrow between packages: open both */
  readonly onOpenPackages: (names: readonly string[]) => void;
};

// A box focused on with a double click: the share of the view it fills, the most it is zoomed in,
// and how long the zoom takes, in milliseconds.
const FOCUS = { share: 0.6, most: 3, duration: 450 } as const;

// The most the map zooms out, as a share of the zoom at which the whole map fits.
const WHOLE = 0.8;

// Two presses make a double click when they come this close: in milliseconds, and in pixels.
const DOUBLE = { time: 400, distance: 6 } as const;

// The count on an arrow between packages, large enough to read when the map is zoomed out.
const COUNT = { font: 22, pad: 12, height: 34 } as const;

type Drag = {
  /** What moves: a box, a band or a package; the name is the box's, the band's id or the package's */
  what: "box" | "band" | "package";
  name: string;
  startX: number;
  startY: number;
  dx: number;
  dy: number;
};

// A box hidden by a tag switch: it carries a tag that is off, and no tag that is on.
function isHiddenByTags(box: Box, hidden: ReadonlySet<string>): boolean {
  return box.tags.length > 0 && box.tags.every((t) => hidden.has(t));
}

export function MapView({
  map,
  selected,
  hiddenTags,
  showAllArrows,
  onSelect,
  onPin,
  closed,
  onTogglePackage,
  onOpenPackages,
}: Props) {
  const svgRef = useRef<SVGSVGElement>(null);
  const zoomRef = useRef<ZoomBehavior<SVGSVGElement, unknown> | null>(null);
  const [transform, setTransform] = useState<ZoomTransform>(zoomIdentity);
  const [drag, setDragState] = useState<Drag | null>(null);
  // The drag as the pointer events see it: a quick drag moves and drops before React renders.
  const dragRef = useRef<Drag | null>(null);
  const setDrag = (d: Drag | null) => {
    dragRef.current = d;
    setDragState(d);
  };
  const fitted = useRef(false);

  const visible = useMemo(() => {
    const bands = map.bands.filter((b) => !closed.has(b.package));
    const shown = new Set(bands.map((b) => b.id));
    const boxes = map.boxes.filter((b) => shown.has(b.band) && !isHiddenByTags(b, hiddenTags));
    const names = new Set(boxes.map((b) => b.name));
    const arrows = map.arrows.filter((a) => names.has(a.from) && names.has(a.to));
    return { ...map, bands, boxes, arrows };
  }, [map, hiddenTags, closed]);

  const hub = useMemo(() => findHub(map), [map]);
  // Every package, band and box has its place from the whole map, whatever is selected, open or
  // hidden: only what is drawn changes, so nothing moves under the reader.
  const placed = useMemo(() => layoutMap(map, hub), [map, hub]);
  const layout = useMemo(() => {
    const bandIds = new Set(visible.bands.map((b) => b.id));
    const names = new Set(visible.boxes.map((b) => b.name));
    return {
      ...placed,
      bands: new Map([...placed.bands].filter(([id]) => bandIds.has(id))),
      boxes: new Map([...placed.boxes].filter(([name]) => names.has(name))),
    };
  }, [placed, visible]);
  const routed = useMemo(() => {
    const arrows = showAllArrows
      ? visible.arrows
      : visible.arrows.filter((a) => a.from === selected || a.to === selected);
    // The cards of closed packages stand in the way like boxes.
    const obstacles = [...layout.packages].filter(([name]) => closed.has(name)).map(([, r]) => r);
    return routeArrows(arrows, layout, { obstacles });
  }, [visible.arrows, layout, selected, showAllArrows, closed]);
  // One arrow for each pair of packages of which one is closed, routed between the packages.
  const between = useMemo(() => {
    const pairs = summarizeArrows(map, closed);
    const arrows = pairs.map((pair) => ({
      name: `${pair.from} → ${pair.to}`,
      from: pair.from,
      to: pair.to,
      derived: false,
      style: { emphasis: "normal" as const, collapsed: false },
    }));
    const routes = routeArrows(
      arrows,
      { ...layout, boxes: layout.packages },
      {
        lead: 24,
        labels: new Map(
          pairs.map((pair) => [`${pair.from} → ${pair.to}`, String(pair.links.length)]),
        ),
        label: COUNT,
      },
    );
    return routes.flatMap((r, i) => {
      const pair = pairs.find((x) => `${x.from} → ${x.to}` === r.name) ?? pairs[i];
      return pair === undefined ? [] : [{ route: r, pair }];
    });
  }, [map, closed, layout]);
  const arrowByName = useMemo(() => new Map(visible.arrows.map((a) => [a.name, a])), [visible]);

  // Pan and zoom on the background.
  useEffect(() => {
    const svg = svgRef.current;
    if (svg === null) return undefined;
    const behavior = zoom<SVGSVGElement, unknown>()
      .scaleExtent([0.1, FOCUS.most])
      .filter((event: Event) => {
        // A pinch on a trackpad arrives as a wheel event with ctrlKey set; a plain scroll pans.
        if (event instanceof WheelEvent) return event.ctrlKey;
        const target = event.target;
        return !(target instanceof Element) || target.closest(".of-box, .of-handle") === null;
      })
      .on("zoom", (event: { transform: ZoomTransform }) => setTransform(event.transform));
    zoomRef.current = behavior;
    select(svg).call(behavior).on("dblclick.zoom", null);
    // A scroll, in either direction, moves the map by as much as it scrolled.
    const pan = (event: WheelEvent) => {
      if (event.ctrlKey) return;
      // A README longer than its card scrolls inside the card.
      const card = event.target instanceof Element ? event.target.closest(".of-readme") : null;
      if (card !== null && card.scrollHeight > card.clientHeight) return;
      event.preventDefault();
      const unit = event.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : 1;
      const k = zoomTransform(svg).k;
      behavior.translateBy(select(svg), (-event.deltaX * unit) / k, (-event.deltaY * unit) / k);
    };
    svg.addEventListener("wheel", pan, { passive: false });
    return () => {
      svg.removeEventListener("wheel", pan);
      select(svg).on(".zoom", null);
    };
  }, []);

  // Zoom out goes as far as the whole map, with room around it; the map first shows whole.
  useEffect(() => {
    const svg = svgRef.current;
    const behavior = zoomRef.current;
    if (svg === null || behavior === null || layout.width === 0) return;
    const { width, height } = svg.getBoundingClientRect();
    const fits = Math.min(1, (width - 40) / layout.width, (height - 40) / layout.height);
    behavior.scaleExtent([fits * WHOLE, FOCUS.most]);
    if (fitted.current) return;
    fitted.current = true;
    behavior.transform(select(svg), zoomIdentity.translate(20, 20).scale(fits));
  }, [layout]);

  // A double click on a box selects it and zooms in on it, until what it holds is large enough to
  // read. The first click changes the selection, which draws the box's arrows over it, so the
  // second may not land on the box: a double click is two presses close in time and place, the
  // first on a box. The zoom waits for the drawing that the selection brings.
  const press = useRef<{ name: string; time: number; x: number; y: number } | null>(null);
  const swallow = useRef(false);
  const focusTarget = useRef<string | undefined>(undefined);
  function pressed(event: React.PointerEvent) {
    const last = press.current;
    const now = event.timeStamp;
    if (
      last !== null &&
      now - last.time < DOUBLE.time &&
      Math.hypot(event.clientX - last.x, event.clientY - last.y) < DOUBLE.distance
    ) {
      press.current = null;
      swallow.current = true;
      event.stopPropagation();
      if (last.name === selected) focusOn(last.name);
      else {
        focusTarget.current = last.name;
        onSelect(last.name);
      }
      return;
    }
    const target = event.target instanceof Element ? event.target.closest(".of-box") : null;
    const name = target instanceof SVGElement ? target.dataset.name : undefined;
    press.current =
      name === undefined ? null : { name, time: now, x: event.clientX, y: event.clientY };
  }
  useEffect(() => {
    const name = focusTarget.current;
    const r = name === undefined ? undefined : layout.boxes.get(name);
    focusTarget.current = undefined;
    if (r !== undefined) zoomOnto(svgRef.current, zoomRef.current, r, focusing);
  }, [layout]);
  const focusing = useRef(0);
  function focusOn(name: string) {
    const r = layout.boxes.get(name);
    if (r !== undefined) zoomOnto(svgRef.current, zoomRef.current, r, focusing);
  }

  function startDrag(event: React.PointerEvent, name: string, what: Drag["what"] = "box") {
    if (event.button !== 0) return;
    event.stopPropagation();
    if (event.currentTarget instanceof Element)
      event.currentTarget.setPointerCapture(event.pointerId);
    setDrag({ what, name, startX: event.clientX, startY: event.clientY, dx: 0, dy: 0 });
  }
  function moveDrag(event: React.PointerEvent) {
    const current = dragRef.current;
    if (current === null) return;
    setDrag({
      ...current,
      dx: (event.clientX - current.startX) / transform.k,
      dy: (event.clientY - current.startY) / transform.k,
    });
  }
  function endDrag(name: string, event: React.PointerEvent) {
    moveDrag(event);
    const done = dragRef.current;
    if (done === null) return;
    const moved = Math.hypot(done.dx, done.dy) > 4;
    setDrag(null);
    if (done.what === "package") {
      const r = layout.packages.get(name);
      if (!moved) onTogglePackage(name);
      else if (r !== undefined)
        onPin(name, {
          x: Math.max(0, Math.round(r.x + done.dx)),
          y: Math.max(0, Math.round(r.y + done.dy)),
        });
      return;
    }
    if (done.what === "band") {
      const r = layout.bands.get(name);
      const pkg = bandOf.get(name)?.package;
      const p = pkg === undefined ? undefined : layout.packages.get(pkg);
      if (moved && r !== undefined && p !== undefined)
        onPin(name, {
          x: Math.max(0, Math.round(r.x + done.dx - p.x - PACKAGE.pad)),
          y: Math.max(0, Math.round(r.y + done.dy - p.y - PACKAGE.header)),
        });
      return;
    }
    if (!moved) {
      onSelect(name === selected ? undefined : name);
      return;
    }
    const rect = layout.boxes.get(name);
    const box = visible.boxes.find((b) => b.name === name);
    const band = box && layout.bands.get(box.band);
    if (rect === undefined || band === undefined) return;
    const origin = bandOrigin(band);
    onPin(name, {
      x: Math.round(rect.x + done.dx - origin.x),
      y: Math.round(rect.y + done.dy - origin.y),
    });
  }

  const bandOf = new Map(visible.bands.map((b) => [b.id, b]));
  const readmes = new Map(map.packages.map((p) => [p.name, p.readme]));
  const ownPackages = new Set(map.packages.filter((p) => p.own).map((p) => p.name));

  // The layers of the map at this zoom: see layers.ts. Boxes show their rows while those can be
  // read; further out, each place shows its name where it fits, and a band or a package shows its
  // name in its middle once nothing inside it shows one.
  const k = transform.k;
  const detail = isReadable(BOX.sortFont, k);
  const boxName = new Map<string, number | undefined>();
  if (!detail)
    for (const [name, r] of layout.boxes) boxName.set(name, fitName(name, r, PLACE.box, k));
  const bandName = new Map<string, { text: string; font: number; middle: boolean } | undefined>();
  const namedBands = new Set<string>();
  if (!detail) {
    const named = new Set<string>();
    for (const b of visible.boxes) if (boxName.get(b.name) !== undefined) named.add(b.band);
    for (const [id, r] of layout.bands) {
      const band = bandOf.get(id);
      const title = band?.group ?? band?.file ?? band?.title ?? "";
      const head = fitPlace(title, { width: r.width, height: BAND.header }, PLACE.band, k);
      const middle = named.has(id)
        ? undefined
        : fitPlace(title, bodyOf(r, BAND.header), PLACE.band, k);
      const place =
        head !== undefined
          ? { ...head, middle: false }
          : middle !== undefined
            ? { ...middle, middle: true }
            : undefined;
      bandName.set(id, place);
      if (place !== undefined) namedBands.add(bandOf.get(id)?.package ?? "");
      else if (named.has(id)) namedBands.add(bandOf.get(id)?.package ?? "");
    }
  }
  const readmeReadable = isReadable(13, k);
  const titleReadable = isReadable(PACKAGE.titleFont, k);
  // A package's name in its middle: when its README cannot be read, or, open, when nothing
  // inside it shows a name.
  const packageName = (name: string, r: Rect) =>
    (closed.has(name) ? !readmeReadable : !detail && !namedBands.has(name))
      ? fitPlace(name, bodyOf(r, PACKAGE.header), PLACE.package, k)
      : undefined;
  // While a band or a package moves, it carries what is inside it.
  const carried = (pkg: string | undefined, band: string | undefined, box?: string): boolean =>
    drag !== null &&
    ((drag.what === "package" && pkg === drag.name) ||
      (drag.what === "band" && band === drag.name) ||
      (drag.what === "box" && box === drag.name));
  const shift = (r: Rect, moving: boolean): Rect =>
    moving && drag !== null ? { ...r, x: r.x + drag.dx, y: r.y + drag.dy } : r;

  return (
    <svg
      ref={svgRef}
      className="map"
      onPointerDownCapture={pressed}
      onClickCapture={(e) => {
        // The click of the second press of a double click does nothing more.
        if (!swallow.current) return;
        swallow.current = false;
        e.stopPropagation();
      }}
      onClick={(e) => {
        if (e.target === svgRef.current) onSelect(undefined);
      }}
    >
      {map.css !== undefined && <style>{map.css}</style>}
      <defs>
        <marker
          id="of-head"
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
        {between.map(({ route, pair }) => (
          <g
            key={route.name}
            className="of-arrow of-package-arrow"
            data-from={pair.from}
            data-to={pair.to}
          >
            <path d={route.d} markerEnd="url(#of-head)" />
          </g>
        ))}
        {[...layout.packages].map(([name, at]) => {
          const r = shift(at, carried(name, undefined));
          const middleName = packageName(name, r);
          return (
            <g key={name} className={ownPackages.has(name) ? "of-package own" : "of-package"}>
              <rect x={r.x} y={r.y} width={r.width} height={r.height} rx={14} />
              <rect
                className="of-handle"
                x={r.x}
                y={r.y}
                width={r.width}
                height={PACKAGE.header}
                onPointerDown={(e) => startDrag(e, name, "package")}
                onPointerMove={moveDrag}
                onPointerUp={(e) => endDrag(name, e)}
              >
                <title>
                  {closed.has(name) ? "Click to open" : "Click to close"} {name}; drag to pin it
                </title>
              </rect>
              {titleReadable && (
                <text x={r.x + PACKAGE.pad} y={r.y + PACKAGE.label} fontSize={PACKAGE.titleFont}>
                  {closed.has(name) ? "▸ " : "▾ "}
                  {name}
                </text>
              )}
              {middleName === undefined ? null : (
                <text
                  className="of-place"
                  x={r.x + r.width / 2}
                  y={
                    r.y + PACKAGE.header + (r.height - PACKAGE.header) / 2 + middleName.font * 0.35
                  }
                  fontSize={middleName.font}
                  textAnchor="middle"
                >
                  {middleName.text}
                </text>
              )}
              {closed.has(name) && readmeReadable && (
                <foreignObject
                  x={r.x + PACKAGE.pad}
                  y={r.y + PACKAGE.header}
                  width={r.width - 2 * PACKAGE.pad}
                  height={r.height - PACKAGE.header - PACKAGE.pad}
                >
                  <div className="of-readme">
                    {readmes.get(name) ? (
                      <Markdown text={readmes.get(name) ?? ""} skipTitle={name} />
                    ) : (
                      <p className="muted">This package has no README.md.</p>
                    )}
                  </div>
                </foreignObject>
              )}
            </g>
          );
        })}
        {between.map(({ route, pair }) => {
          const count = String(pair.links.length);
          const width = count.length * COUNT.font * 0.62 + 2 * COUNT.pad;
          return (
            <g key={route.name} className="of-arrow of-package-arrow">
              <g
                className="of-arrow-label"
                onClick={() => onOpenPackages([pair.from, pair.to])}
                transform={countScale(route.label, k)}
              >
                <title>
                  {`${pair.links.length} link${pair.links.length === 1 ? "" : "s"} from ${pair.from} to ${pair.to}: ${pair.links.join(", ")}. Click to open both packages.`}
                </title>
                <rect
                  x={route.label.x - width / 2}
                  y={route.label.y - COUNT.height / 2}
                  width={width}
                  height={COUNT.height}
                  rx={COUNT.height / 2}
                />
                <text
                  x={route.label.x}
                  y={route.label.y + COUNT.font * 0.36}
                  fontSize={COUNT.font}
                  textAnchor="middle"
                >
                  {count}
                </text>
              </g>
            </g>
          );
        })}
        {[...layout.bands].map(([id, at]) => {
          const band = bandOf.get(id);
          const r = shift(at, carried(band?.package, id));
          return (
            <g
              key={id}
              className="of-band"
              data-file={band?.file}
              data-group={band?.group}
              data-package={band?.package}
            >
              <rect x={r.x} y={r.y} width={r.width} height={r.height} rx={8} />
              <rect
                className="of-handle"
                x={r.x}
                y={r.y}
                width={r.width}
                height={BAND.header}
                onPointerDown={(e) => startDrag(e, id, "band")}
                onPointerMove={moveDrag}
                onPointerUp={(e) => endDrag(id, e)}
              >
                <title>Drag to pin this band</title>
              </rect>
              {detail ? (
                <text x={r.x + BAND.pad} y={r.y + BAND.label} fontSize={BAND.titleFont}>
                  {band?.group ?? band?.file ?? band?.title}
                </text>
              ) : (
                (() => {
                  const place = bandName.get(id);
                  if (place === undefined) return null;
                  const y = place.middle
                    ? r.y + BAND.header + (r.height - BAND.header) / 2 + place.font * 0.35
                    : r.y + BAND.header / 2 + place.font * 0.35;
                  return (
                    <text
                      className={place.middle ? "of-place" : undefined}
                      x={place.middle ? r.x + r.width / 2 : r.x + BAND.pad}
                      y={y}
                      fontSize={place.font}
                      textAnchor={place.middle ? "middle" : "start"}
                    >
                      {place.text}
                    </text>
                  );
                })()
              )}
            </g>
          );
        })}
        {routed.map((a) => {
          const arrow = arrowByName.get(a.name);
          const width = textWidth(a.name) + LABEL.pad;
          return (
            <g
              key={a.name}
              className={`of-arrow emphasis-${arrow?.style.emphasis ?? "normal"}${arrow?.derived ? " derived" : ""}`}
              data-name={a.name}
              data-from={a.from}
              data-to={a.to}
              style={arrow?.style.color ? { ["--c" as string]: arrow.style.color } : undefined}
            >
              <path d={a.d} markerEnd="url(#of-head)" />
              {isReadable(LABEL.font, k) && (
                <g className="of-arrow-label" onClick={() => onSelect(a.name)}>
                  <title>{arrow?.reads ?? a.name}</title>
                  <rect
                    x={a.label.x - width / 2}
                    y={a.label.y - LABEL.height / 2}
                    width={width}
                    height={LABEL.height}
                    rx={4}
                  />
                  <text x={a.label.x} y={a.label.y + 4} fontSize={LABEL.font} textAnchor="middle">
                    {a.name}
                  </text>
                </g>
              )}
            </g>
          );
        })}
        {visible.boxes.map((box) => {
          const r = layout.boxes.get(box.name);
          if (r === undefined) return null;
          const moving = carried(bandOf.get(box.band)?.package, box.band, box.name);
          return (
            <BoxView
              key={box.name}
              box={box}
              rect={shift(r, moving)}
              selected={box.name === selected}
              detail={detail}
              nameFont={boxName.get(box.name)}
              related={
                selected !== undefined &&
                visible.arrows.some(
                  (a) =>
                    (a.from === selected && a.to === box.name) ||
                    (a.to === selected && a.from === box.name),
                )
              }
              onPointerDown={(e) => startDrag(e, box.name)}
              onPointerMove={moveDrag}
              onPointerUp={(e) => endDrag(box.name, e)}
            />
          );
        })}
      </g>
    </svg>
  );
}

// Zooms the map onto a rectangle, easing there unless the reader asks for less motion. A newer
// zoom stops one under way: each takes the next number of `running`.
function zoomOnto(
  svg: SVGSVGElement | null,
  behavior: ZoomBehavior<SVGSVGElement, unknown> | null,
  r: Rect,
  running: { current: number },
) {
  if (svg === null || behavior === null) return;
  const { width, height } = svg.getBoundingClientRect();
  const from = zoomTransform(svg);
  const to = Math.max(
    behavior.scaleExtent()[0],
    Math.min(FOCUS.most, (width * FOCUS.share) / r.width, (height * FOCUS.share) / r.height),
  );
  const [x0, y0] = from.invert([width / 2, height / 2]);
  const x1 = r.x + r.width / 2;
  const y1 = r.y + r.height / 2;
  const at = (t: number): ZoomTransform => {
    const k = from.k * (to / from.k) ** t;
    const x = x0 + (x1 - x0) * t;
    const y = y0 + (y1 - y0) * t;
    return zoomIdentity.translate(width / 2 - x * k, height / 2 - y * k).scale(k);
  };
  const id = ++running.current;
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
    behavior.transform(select(svg), at(1));
    return;
  }
  const start = performance.now();
  const step = (now: number) => {
    if (id !== running.current) return;
    const t = Math.min(1, (now - start) / FOCUS.duration);
    // Eased in and out.
    const e = t < 0.5 ? 4 * t ** 3 : 1 - (-2 * t + 2) ** 3 / 2;
    behavior.transform(select(svg), at(e));
    if (t < 1) requestAnimationFrame(step);
  };
  requestAnimationFrame(step);
}

function textWidth(text: string): number {
  return text.length * LABEL.font * BOX.charWidth;
}

type BoxProps = {
  readonly box: Box;
  readonly rect: Rect;
  readonly selected: boolean;
  readonly related: boolean;
  /** Whether the box shows its header and rows; when not, only its name, if it fits */
  readonly detail: boolean;
  /** The font of its name in its middle, when it does not show detail */
  readonly nameFont: number | undefined;
  readonly onPointerDown: (e: React.PointerEvent) => void;
  readonly onPointerMove: (e: React.PointerEvent) => void;
  readonly onPointerUp: (e: React.PointerEvent) => void;
};

function BoxView({ box, rect, selected, related, detail, nameFont, ...handlers }: BoxProps) {
  const rows = visibleRows(box);
  const classes = [
    "of-box",
    `sort-${box.sort}`,
    `emphasis-${box.style.emphasis}`,
    selected ? "selected" : "",
    related ? "related" : "",
    box.future ? "future" : "",
    box.pending ? "pending" : "",
    box.anchor ? "pinned" : "",
    box.style.color ? "colored" : "",
  ].join(" ");
  return (
    <g
      className={classes}
      data-name={box.name}
      data-sort={box.sort}
      data-file={box.file}
      data-package={box.package}
      data-tags={box.tags.join(" ")}
      transform={`translate(${rect.x},${rect.y})`}
      style={box.style.color ? { ["--c" as string]: box.style.color } : undefined}
      {...handlers}
    >
      <rect className="of-box-body" width={rect.width} height={rect.height} rx={6} />
      {!detail && nameFont !== undefined && (
        <text
          className="of-box-name"
          x={rect.width / 2}
          y={rect.height / 2 + nameFont * 0.35}
          fontSize={nameFont}
          textAnchor="middle"
        >
          {box.name}
        </text>
      )}
      {detail && (
        <>
          <path
            className="of-box-header"
            d={`M0,6 a6,6 0 0 1 6,-6 h${rect.width - 12} a6,6 0 0 1 6,6 v${BOX.header - 6} h${-rect.width} z`}
          />
          <text className="of-box-name" x={12} y={19} fontSize={BOX.nameFont}>
            {box.name}
          </text>
          <text
            className="of-box-sort"
            x={rect.width - 10}
            y={19}
            fontSize={BOX.sortFont}
            textAnchor="end"
            letterSpacing={BOX.sortSpacing}
          >
            {box.anchor ? "📌 " : ""}
            {sortLabel(box).toUpperCase()}
          </text>
          {rows.map((row, i) => {
            const y = BOX.header + BOX.rowsPad / 2 + i * BOX.row + 15;
            return (
              <g key={row.name + i} className={`of-row ${row.sort}`}>
                <text x={BOX.rowInset + 4} y={y} fontSize={BOX.rowFont} className="of-row-name">
                  {row.name}
                </text>
                <text
                  x={rect.width - BOX.rowInset - 4}
                  y={y}
                  fontSize={BOX.noteFont}
                  textAnchor="end"
                  className="of-row-note"
                >
                  {rowNote(row)}
                </text>
              </g>
            );
          })}
        </>
      )}
    </g>
  );
}

// A count on an arrow between packages grows as the map zooms out, so it stays readable.
function countScale(at: { readonly x: number; readonly y: number }, k: number): string | undefined {
  const s = Math.max(1, PLACE.box / (COUNT.font * k));
  return s === 1
    ? undefined
    : `translate(${at.x},${at.y}) scale(${s}) translate(${-at.x},${-at.y})`;
}
