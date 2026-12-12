import { describe, expect, it } from "vitest";

import { parseInline, parseMarkdown } from "./markdown";

describe("parseMarkdown", () => {
  it("leaves out front matter and reads headings and paragraphs", () => {
    const blocks = parseMarkdown("---\ntitle: X\n---\n\n# Viber\n\nOne line\nand the next.\n");
    expect(blocks).toEqual([
      { kind: "heading", level: 1, text: [{ kind: "text", text: "Viber" }] },
      { kind: "paragraph", text: [{ kind: "text", text: "One line and the next." }] },
    ]);
  });

  it("reads a table, a list and fenced code", () => {
    const blocks = parseMarkdown(
      "| A | B |\n|---|---|\n| 1 | 2 |\n\n- one\n- two\n\n```\nof-lang check\n```\n",
    );
    expect(blocks.map((b) => b.kind)).toEqual(["table", "list", "code"]);
    expect(blocks[0]).toMatchObject({ head: [[{ text: "A" }], [{ text: "B" }]] });
    expect(blocks[1]).toMatchObject({
      ordered: false,
      items: [[{ text: "one" }], [{ text: "two" }]],
    });
    expect(blocks[2]).toEqual({ kind: "code", text: "of-lang check" });
  });
});

describe("parseInline", () => {
  it("reads code, bold, italics and links, and keeps a link's text only", () => {
    expect(parseInline("a `b` **c** _d_ [e](defs/x.of.yaml)")).toEqual([
      { kind: "text", text: "a " },
      { kind: "code", text: "b" },
      { kind: "text", text: " " },
      { kind: "strong", children: [{ kind: "text", text: "c" }] },
      { kind: "text", text: " " },
      { kind: "em", children: [{ kind: "text", text: "d" }] },
      { kind: "text", text: " " },
      { kind: "link", children: [{ kind: "text", text: "e" }] },
    ]);
  });

  it("does not read an underscore inside a word as italics", () => {
    expect(parseInline("snake_case_name")).toEqual([{ kind: "text", text: "snake_case_name" }]);
  });
});
