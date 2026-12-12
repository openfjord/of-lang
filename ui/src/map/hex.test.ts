// @vitest-environment node
import { describe, expect, it } from "vitest";

import { box, mapOf } from "./fixture.test-helpers";
import { hexDistance, layoutHex, neighboursOf, type Cell } from "./hex";

const key = (c: Cell) => `${c.q},${c.r}`;

const sample = (() => {
  const boxes = [
    ...["Account", "Device", "Phone", "Contact", "Block"].map((n) =>
      box(n, "accounts", { pkg: "@v/core" }),
    ),
    ...["Chat", "Message", "Member"].map((n) => box(n, "chats", { pkg: "@v/core" })),
    ...["Wallet", "Transfer"].map((n) => box(n, "pay", { pkg: "@v/pay" })),
    ...["Bot", "BotMessage"].map((n) => box(n, "bots", { pkg: "@v/bots" })),
  ];
  return {
    ...mapOf(
      boxes,
      [
        ["owns", "Account", "Device"],
        ["has", "Account", "Phone"],
        ["of", "Contact", "Account"],
        ["blocks", "Block", "Account"],
        ["in", "Message", "Chat"],
        ["member", "Member", "Chat"],
        ["who", "Member", "Account"],
        ["wallet", "Wallet", "Account"],
        ["from", "Transfer", "Wallet"],
        ["botOf", "Bot", "Account"],
        ["sent", "BotMessage", "Bot"],
        ["to", "BotMessage", "Chat"],
      ],
      [
        ["accounts", "@v/core"],
        ["chats", "@v/core"],
        ["pay", "@v/pay"],
        ["bots", "@v/bots"],
      ],
    ),
  };
})();

describe("layoutHex", () => {
  const l = layoutHex(sample, "@v/core");

  it("gives every definition a cell of its own", () => {
    expect(l.cells.size).toBe(sample.boxes.length);
    expect(new Set([...l.cells.values()].map(key)).size).toBe(sample.boxes.length);
  });

  it("keeps an empty cell between packages", () => {
    const pkgAt = new Map([...l.cells].map(([n, c]) => [key(c), l.owner.get(n)?.pkg]));
    for (const [n, c] of l.cells)
      for (const m of neighboursOf(c)) {
        const other = pkgAt.get(key(m));
        if (other !== undefined) expect(other).toBe(l.owner.get(n)?.pkg);
      }
  });

  it("keeps each file one connected area", () => {
    for (const file of ["accounts", "chats", "pay", "bots"]) {
      const mine = [...l.cells].filter(([n]) => l.owner.get(n)?.file === file).map(([, c]) => c);
      const keys = new Set(mine.map(key));
      const first = mine[0];
      if (first === undefined) throw new Error(`no cells in ${file}`);
      const seen = new Set([key(first)]);
      const todo = [first];
      for (let c = todo.pop(); c !== undefined; c = todo.pop()) {
        for (const m of neighboursOf(c))
          if (keys.has(key(m)) && !seen.has(key(m))) {
            seen.add(key(m));
            todo.push(m);
          }
      }
      expect(seen.size).toBe(mine.length);
    }
  });

  it("puts a definition next to the one it links to, inside its file", () => {
    const at = (n: string): Cell => {
      const c = l.cells.get(n);
      if (c === undefined) throw new Error(`no cell for ${n}`);
      return c;
    };
    expect(hexDistance(at("Account"), at("Device"))).toBe(1);
    expect(hexDistance(at("Transfer"), at("Wallet"))).toBe(1);
  });

  it("gives the same cells for the same map", () => {
    expect([...layoutHex(structuredClone(sample), "@v/core").cells]).toEqual([...l.cells]);
  });
});
