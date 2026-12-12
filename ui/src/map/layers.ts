// What the map draws at a zoom: the layers of a map. Every shape keeps its place at every zoom;
// only the text changes. Detail (rows, the names on arrows, READMEs) is drawn at its own size, and
// only while that size can be read. Names of places (boxes, files, packages) are drawn at a fixed
// size on the screen, and only where they fit inside their own shape; a larger place shows its
// name in its middle only once the places inside it show none, as a map names a country only
// where it no longer names its towns.
import { textWidth, type Rect } from "./layout";

/** The least height, in pixels on the screen, at which text can be read */
export const READABLE = 7;

/** The size on the screen of the name of each sort of place, in pixels */
export const PLACE = { box: 12, band: 13, package: 16 } as const;

/** Whether text of this font size, in map units, can be read at zoom k. */
export function isReadable(font: number, k: number): boolean {
  return font * k >= READABLE;
}

/**
 * The font size, in map units, at which a name is `px` pixels high on the screen at zoom k, if
 * it fits inside the given room with a margin; otherwise undefined.
 */
export function fitName(
  name: string,
  room: { readonly width: number; readonly height: number },
  px: number,
  k: number,
): number | undefined {
  const font = px / k;
  const margin = 8 / k;
  if (textWidth(name, font) > room.width - 2 * margin) return undefined;
  if (font > room.height * 0.7) return undefined;
  return font;
}

/** The room in the middle of a place, under its header strip. */
export function bodyOf(r: Rect, header: number): Rect {
  return { x: r.x, y: r.y + header, width: r.width, height: Math.max(0, r.height - header) };
}

/**
 * The name to show and its font: the whole name if it fits, or else its short form, the last
 * part of a path or a package name, without the extension of a file of definitions.
 */
export function fitPlace(
  name: string,
  room: { readonly width: number; readonly height: number },
  px: number,
  k: number,
): { readonly text: string; readonly font: number } | undefined {
  const short = (name.split("/").pop() ?? name).replace(/\.of\.ya?ml$/, "");
  for (const text of short === name ? [name] : [name, short]) {
    const font = fitName(text, room, px, k);
    if (font !== undefined) return { text, font };
  }
  return undefined;
}
