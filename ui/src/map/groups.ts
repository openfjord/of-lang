// The groups of definitions that the hexagon map selects when zoomed out: a package at zoom
// level 0, and at level 1 a top-level entry of a package, that is a file or a folder right under
// the folders all its files share (defs). A group's key goes in the address: a package's is its
// name, such as @viber/core; a top-level entry's is its package and its name, with a slash after
// a folder's name, such as @viber/core:accounts and @viber/core:actions/.
import { fileNamesOf } from "./hex";
import type { MapData } from "./layout";

/** A file's top-level entry: the file itself, or the folder it is in */
export type TopEntry = {
  readonly key: string;
  /** The entry's name, without a folder's slash, such as actions */
  readonly name: string;
  readonly folder: boolean;
  /** The file's own name, from the top-level folder, such as actions/chats */
  readonly fileName: string;
};

/** The top-level entry of each file of the map, by the file's id (its band) */
export function topEntriesOf(map: MapData): Map<string, TopEntry> {
  const byPackage = new Map<string, { id: string; path: string }[]>();
  for (const b of map.bands)
    byPackage.set(b.package, [
      ...(byPackage.get(b.package) ?? []),
      { id: b.id, path: b.file ?? b.title },
    ]);
  const out = new Map<string, TopEntry>();
  for (const [pkg, list] of byPackage) {
    const names = fileNamesOf(list.map((f) => f.path));
    for (const f of list) {
      const fileName = names.get(f.path) ?? f.path;
      const parts = fileName.split("/");
      const folder = parts.length > 1;
      const name = folder ? (parts[0] ?? "") : fileName;
      out.set(f.id, { key: `${pkg}:${name}${folder ? "/" : ""}`, name, folder, fileName });
    }
  }
  return out;
}

/** The zoom level a group belongs to: 0 for a package, 1 for a top-level entry */
export function groupLevelOf(key: string): 0 | 1 {
  return key.includes(":") ? 1 : 0;
}

/** How a group is named to a reader: a package by its name; an entry by its package and name */
export function groupTitleOf(key: string): string {
  const at = key.indexOf(":");
  return at < 0 ? key : `${key.slice(0, at)} ${key.slice(at + 1).replace(/\/$/, "")}`;
}

/** The group a definition is in at a level, or the definition itself past level 1 */
export function groupOfDefinition(
  map: MapData,
  tops: ReadonlyMap<string, TopEntry>,
  name: string,
  level: number,
): string | undefined {
  const box = map.boxes.find((b) => b.name === name);
  if (box === undefined) return undefined;
  if (level === 0) return box.package;
  if (level === 1) return tops.get(box.band)?.key;
  return name;
}

/** A link between two groups, and the number of links between their definitions it stands for */
export type GroupLink = { readonly key: string; readonly links: number };

/** What the side panel tells of a group */
export type GroupSummary = {
  readonly key: string;
  readonly title: string;
  readonly kind: "package" | "folder" | "file";
  readonly files: readonly { readonly name: string; readonly definitions: readonly string[] }[];
  /** The groups, at the same level, it links to, most links first */
  readonly outgoing: readonly GroupLink[];
  /** The groups, at the same level, that link to it, most links first */
  readonly incoming: readonly GroupLink[];
};

/** Describes a group, or undefined when the map has no such group */
export function describeGroup(map: MapData, key: string): GroupSummary | undefined {
  const tops = topEntriesOf(map);
  const level = groupLevelOf(key);
  const groupOf = new Map(
    map.boxes.map((b) => [b.name, level === 0 ? b.package : tops.get(b.band)?.key]),
  );
  const members = map.boxes.filter((b) => groupOf.get(b.name) === key);
  if (members.length === 0) return undefined;
  const files = new Map<string, string[]>();
  for (const b of members) {
    const name = tops.get(b.band)?.fileName ?? b.band;
    files.set(name, [...(files.get(name) ?? []), b.name]);
  }
  const outgoing = new Map<string, number>();
  const incoming = new Map<string, number>();
  for (const a of map.arrows) {
    const from = groupOf.get(a.from);
    const to = groupOf.get(a.to);
    if (from === undefined || to === undefined || from === to) continue;
    if (from === key) outgoing.set(to, (outgoing.get(to) ?? 0) + 1);
    if (to === key) incoming.set(from, (incoming.get(from) ?? 0) + 1);
  }
  const sorted = (m: Map<string, number>): GroupLink[] =>
    [...m]
      .map(([k, links]) => ({ key: k, links }))
      .sort((a, b) => b.links - a.links || (a.key < b.key ? -1 : 1));
  const top = [...tops.values()].find((t) => t.key === key);
  return {
    key,
    title: groupTitleOf(key),
    kind: level === 0 ? "package" : top?.folder === true ? "folder" : "file",
    files: [...files]
      .sort(([a], [b]) => (a < b ? -1 : 1))
      .map(([name, definitions]) => ({ name, definitions: definitions.toSorted() })),
    outgoing: sorted(outgoing),
    incoming: sorted(incoming),
  };
}
