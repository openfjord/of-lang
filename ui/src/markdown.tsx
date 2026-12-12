// A small Markdown reader for the README of a package: headings, paragraphs, lists, quotes,
// fenced code and tables, with code, bold, italics and links inside them. It makes React
// elements, never HTML from the text, so a README cannot run anything in the app. A link shows
// as its text: its target is a file of the package, which the app does not open.
import type { ReactNode } from "react";

export type Inline =
  | { readonly kind: "text"; readonly text: string }
  | { readonly kind: "code"; readonly text: string }
  | { readonly kind: "strong" | "em" | "link"; readonly children: readonly Inline[] };

export type Block =
  | { readonly kind: "heading"; readonly level: number; readonly text: readonly Inline[] }
  | { readonly kind: "paragraph"; readonly text: readonly Inline[] }
  | { readonly kind: "quote"; readonly text: readonly Inline[] }
  | { readonly kind: "list"; readonly ordered: boolean; readonly items: readonly Inline[][] }
  | { readonly kind: "code"; readonly text: string }
  | {
      readonly kind: "table";
      readonly head: readonly Inline[][];
      readonly rows: readonly Inline[][][];
    };

const HEADING = /^(#{1,6})\s+(.*)$/;
const HEADING_TAGS = ["h2", "h3", "h4", "h5", "h6"] as const;
const BULLET = /^\s*[-*+]\s+(.*)$/;
const NUMBERED = /^\s*\d+[.)]\s+(.*)$/;
const FENCE = /^\s*(```|~~~)/;
const TABLE_RULE = /^\s*\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)*\|?\s*$/;

/** Reads the blocks of a Markdown text. Front matter, between two lines of ---, is left out. */
export function parseMarkdown(source: string): Block[] {
  let lines = source.replace(/\r\n?/g, "\n").split("\n");
  if (lines[0]?.trim() === "---") {
    const end = lines.findIndex((l, i) => i > 0 && l.trim() === "---");
    if (end > 0) lines = lines.slice(end + 1);
  }
  const blocks: Block[] = [];
  let i = 0;
  const at = (n: number) => lines[n] ?? "";
  const isBlank = (n: number) => at(n).trim() === "";
  const startsBlock = (n: number) =>
    HEADING.test(at(n)) ||
    FENCE.test(at(n)) ||
    BULLET.test(at(n)) ||
    NUMBERED.test(at(n)) ||
    at(n).startsWith(">") ||
    (at(n).includes("|") && TABLE_RULE.test(at(n + 1)));
  while (i < lines.length) {
    const line = at(i);
    if (isBlank(i)) {
      i++;
      continue;
    }
    const heading = HEADING.exec(line);
    if (heading) {
      blocks.push({
        kind: "heading",
        level: heading[1]?.length ?? 1,
        text: parseInline(heading[2] ?? ""),
      });
      i++;
      continue;
    }
    if (FENCE.test(line)) {
      const code: string[] = [];
      i++;
      while (i < lines.length && !FENCE.test(at(i))) code.push(at(i++));
      i++;
      blocks.push({ kind: "code", text: code.join("\n") });
      continue;
    }
    if (line.includes("|") && TABLE_RULE.test(at(i + 1))) {
      const head = splitRow(line);
      i += 2;
      const rows: Inline[][][] = [];
      while (i < lines.length && !isBlank(i) && at(i).includes("|")) rows.push(splitRow(at(i++)));
      blocks.push({ kind: "table", head, rows });
      continue;
    }
    const bullet = BULLET.test(line);
    if (bullet || NUMBERED.test(line)) {
      const marker = bullet ? BULLET : NUMBERED;
      const items: string[] = [];
      while (i < lines.length && !isBlank(i)) {
        const item = marker.exec(at(i));
        if (item) items.push(item[1] ?? "");
        else if (items.length > 0) items[items.length - 1] += " " + at(i).trim();
        i++;
      }
      blocks.push({ kind: "list", ordered: !bullet, items: items.map(parseInline) });
      continue;
    }
    if (line.startsWith(">")) {
      const quote: string[] = [];
      while (i < lines.length && at(i).startsWith(">")) quote.push(at(i++).replace(/^>\s?/, ""));
      blocks.push({ kind: "quote", text: parseInline(quote.join(" ")) });
      continue;
    }
    const text: string[] = [line.trim()];
    i++;
    while (i < lines.length && !isBlank(i) && !startsBlock(i)) text.push(at(i++).trim());
    blocks.push({ kind: "paragraph", text: parseInline(text.join(" ")) });
  }
  return blocks;
}

function splitRow(line: string): Inline[][] {
  return line
    .trim()
    .replace(/^\|/, "")
    .replace(/\|$/, "")
    .split("|")
    .map((cell) => parseInline(cell.trim()));
}

/** Reads code, bold, italics and links in one line of text. An image shows as its text. */
export function parseInline(text: string): Inline[] {
  const out: Inline[] = [];
  let plain = "";
  const flush = () => {
    if (plain !== "") out.push({ kind: "text", text: plain });
    plain = "";
  };
  let i = 0;
  while (i < text.length) {
    const rest = text.slice(i);
    const code = /^`([^`]+)`/.exec(rest);
    const link = /^!?\[([^\]]*)\]\(([^)\s]*)(?:\s+"[^"]*")?\)/.exec(rest);
    const strong = /^(\*\*|__)(.+?)\1/.exec(rest);
    const em = /^(\*|_)([^*_\s](?:.*?[^*_\s])?)\1(?![*_])/.exec(rest);
    const match = code ?? link ?? strong ?? em;
    if (match === null || (em !== null && match === em && /\w/.test(text[i - 1] ?? ""))) {
      plain += text[i];
      i++;
      continue;
    }
    flush();
    if (match === code) out.push({ kind: "code", text: code[1] ?? "" });
    else if (match === link) out.push({ kind: "link", children: parseInline(link[1] ?? "") });
    else if (match === strong) out.push({ kind: "strong", children: parseInline(strong[2] ?? "") });
    else out.push({ kind: "em", children: parseInline(match[2] ?? "") });
    i += match[0].length;
  }
  flush();
  return out;
}

function renderInline(items: readonly Inline[]): ReactNode {
  return items.map((item, i) => {
    switch (item.kind) {
      case "text":
        return item.text;
      case "code":
        return <code key={i}>{item.text}</code>;
      case "strong":
        return <strong key={i}>{renderInline(item.children)}</strong>;
      case "em":
        return <em key={i}>{renderInline(item.children)}</em>;
      case "link":
        return (
          <span key={i} className="md-link">
            {renderInline(item.children)}
          </span>
        );
      default:
        return null;
    }
  });
}

function renderBlock(block: Block, key: number): ReactNode {
  switch (block.kind) {
    case "heading": {
      // A heading of the README goes one level down: the card's own title is above it.
      const Tag = HEADING_TAGS[Math.min(block.level, HEADING_TAGS.length) - 1] ?? "h6";
      return <Tag key={key}>{renderInline(block.text)}</Tag>;
    }
    case "paragraph":
      return <p key={key}>{renderInline(block.text)}</p>;
    case "quote":
      return <blockquote key={key}>{renderInline(block.text)}</blockquote>;
    case "code":
      return (
        <pre key={key}>
          <code>{block.text}</code>
        </pre>
      );
    case "list": {
      const items = block.items.map((item, i) => <li key={i}>{renderInline(item)}</li>);
      return block.ordered ? <ol key={key}>{items}</ol> : <ul key={key}>{items}</ul>;
    }
    case "table":
      return (
        <table key={key}>
          <thead>
            <tr>
              {block.head.map((cell, i) => (
                <th key={i}>{renderInline(cell)}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {block.rows.map((row, r) => (
              <tr key={r}>
                {row.map((cell, i) => (
                  <td key={i}>{renderInline(cell)}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      );
    default:
      return null;
  }
}

/** Shows a Markdown text. A first heading that only repeats `skipTitle` is left out. */
export function Markdown({
  text,
  skipTitle,
}: {
  readonly text: string;
  readonly skipTitle?: string;
}) {
  const blocks = parseMarkdown(text);
  const first = blocks[0];
  const repeats =
    first?.kind === "heading" &&
    first.text.map((t) => (t.kind === "text" || t.kind === "code" ? t.text : "")).join("") ===
      skipTitle;
  return <>{(repeats ? blocks.slice(1) : blocks).map(renderBlock)}</>;
}
