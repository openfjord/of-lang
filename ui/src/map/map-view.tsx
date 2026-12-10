// The map: packages, bands and boxes drawn in SVG, laid out by layout.ts, with the arrows of the
// selected box routed by route.ts. Scrolling and dragging the background pan, a pinch (or a wheel
// with Ctrl held) zooms; dragging a box pins it where it is dropped.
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
import { LABEL, routeArrows } from "./route";

type Props = {
  readonly map: MapData;
  readonly selected: string | undefined;
  readonly hiddenTags: ReadonlySet<string>;
  readonly showAllArrows: boolean;
  readonly onSelect: (name: string | undefined) => void;
  /** A box dropped somewhere new: its position from the origin of its band */
  readonly onPin: (name: string, at: { x: number; y: number }) => void;
};

type Drag = { name: string; startX: number; startY: number; dx: number; dy: number };

// A box hidden by a tag switch: it carries a tag that is off, and no tag that is on.
function isHiddenByTags(box: Box, hidden: ReadonlySet<string>): boolean {
  return box.tags.length > 0 && box.tags.every((t) => hidden.has(t));
}

export function MapView({ map, selected, hiddenTags, showAllArrows, onSelect, onPin }: Props) {
  const svgRef = useRef<SVGSVGElement>(null);
  const zoomRef = useRef<ZoomBehavior<SVGSVGElement, unknown> | null>(null);
  const [transform, setTransform] = useState<ZoomTransform>(zoomIdentity);
  const [drag, setDrag] = useState<Drag | null>(null);
  const fitted = useRef(false);

  const visible = useMemo(() => {
    const boxes = map.boxes.filter((b) => !isHiddenByTags(b, hiddenTags));
    const names = new Set(boxes.map((b) => b.name));
    const arrows = map.arrows.filter((a) => names.has(a.from) && names.has(a.to));
    return { ...map, boxes, arrows };
  }, [map, hiddenTags]);

  const focus = useMemo(
    () => new Set(selected !== undefined && !showAllArrows ? [selected] : []),
    [selected, showAllArrows],
  );
  const layout = useMemo(() => layoutMap(visible, focus), [visible, focus]);
  const routed = useMemo(() => {
    const arrows = showAllArrows
      ? visible.arrows
      : visible.arrows.filter((a) => a.from === selected || a.to === selected);
    return routeArrows(arrows, layout);
  }, [visible.arrows, layout, selected, showAllArrows]);
  const arrowByName = useMemo(() => new Map(visible.arrows.map((a) => [a.name, a])), [visible]);

  // Pan and zoom on the background.
  useEffect(() => {
    const svg = svgRef.current;
    if (svg === null) return undefined;
    const behavior = zoom<SVGSVGElement, unknown>()
      .scaleExtent([0.1, 3])
      .filter((event: Event) => {
        // A pinch on a trackpad arrives as a wheel event with ctrlKey set; a plain scroll pans.
        if (event instanceof WheelEvent) return event.ctrlKey;
        const target = event.target;
        return !(target instanceof Element) || target.closest(".of-box") === null;
      })
      .on("zoom", (event: { transform: ZoomTransform }) => setTransform(event.transform));
    zoomRef.current = behavior;
    select(svg).call(behavior).on("dblclick.zoom", null);
    // A scroll, in either direction, moves the map by as much as it scrolled.
    const pan = (event: WheelEvent) => {
      if (event.ctrlKey) return;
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

  // Fit the map in view the first time it is drawn.
  useEffect(() => {
    const svg = svgRef.current;
    const behavior = zoomRef.current;
    if (svg === null || behavior === null || fitted.current || layout.width === 0) return;
    fitted.current = true;
    const { width, height } = svg.getBoundingClientRect();
    const k = Math.min(1, (width - 40) / layout.width, (height - 40) / layout.height);
    behavior.transform(select(svg), zoomIdentity.translate(20, 20).scale(k));
  }, [layout]);

  function startDrag(event: React.PointerEvent, name: string) {
    if (event.button !== 0) return;
    if (event.currentTarget instanceof Element)
      event.currentTarget.setPointerCapture(event.pointerId);
    setDrag({ name, startX: event.clientX, startY: event.clientY, dx: 0, dy: 0 });
  }
  function moveDrag(event: React.PointerEvent) {
    if (drag === null) return;
    setDrag({
      ...drag,
      dx: (event.clientX - drag.startX) / transform.k,
      dy: (event.clientY - drag.startY) / transform.k,
    });
  }
  function endDrag(name: string) {
    if (drag === null) return;
    const moved = Math.hypot(drag.dx, drag.dy) > 4;
    setDrag(null);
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
      x: Math.round(rect.x + drag.dx - origin.x),
      y: Math.round(rect.y + drag.dy - origin.y),
    });
  }

  const bandOf = new Map(visible.bands.map((b) => [b.id, b]));
  const ownPackages = new Set(map.packages.filter((p) => p.own).map((p) => p.name));

  return (
    <svg
      ref={svgRef}
      className="map"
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
        {[...layout.packages].map(([name, r]) => (
          <g key={name} className={ownPackages.has(name) ? "of-package own" : "of-package"}>
            <rect x={r.x} y={r.y} width={r.width} height={r.height} rx={14} />
            <text x={r.x + PACKAGE.pad} y={r.y + PACKAGE.label} fontSize={PACKAGE.titleFont}>
              {name}
            </text>
          </g>
        ))}
        {[...layout.bands].map(([id, r]) => {
          const band = bandOf.get(id);
          return (
            <g
              key={id}
              className="of-band"
              data-file={band?.file}
              data-group={band?.group}
              data-package={band?.package}
            >
              <rect x={r.x} y={r.y} width={r.width} height={r.height} rx={8} />
              <text x={r.x + BAND.pad} y={r.y + BAND.label} fontSize={BAND.titleFont}>
                {band?.group ?? band?.file ?? band?.title}
              </text>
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
            </g>
          );
        })}
        {visible.boxes.map((box) => {
          const r = layout.boxes.get(box.name);
          if (r === undefined) return null;
          const moving = drag?.name === box.name;
          return (
            <BoxView
              key={box.name}
              box={box}
              rect={moving ? { ...r, x: r.x + drag.dx, y: r.y + drag.dy } : r}
              selected={box.name === selected}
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
              onPointerUp={() => endDrag(box.name)}
            />
          );
        })}
      </g>
    </svg>
  );
}

function textWidth(text: string): number {
  return text.length * LABEL.font * BOX.charWidth;
}

type BoxProps = {
  readonly box: Box;
  readonly rect: Rect;
  readonly selected: boolean;
  readonly related: boolean;
  readonly onPointerDown: (e: React.PointerEvent) => void;
  readonly onPointerMove: (e: React.PointerEvent) => void;
  readonly onPointerUp: () => void;
};

function BoxView({ box, rect, selected, related, ...handlers }: BoxProps) {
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
    </g>
  );
}
