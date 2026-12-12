import { describe, expect, it } from "vitest";

import { box, mapOf } from "./fixture.test-helpers";
import { findHub, summarizeArrows } from "./summary";

const core = "@viber/core";
const plus = "@viber/plus";
const pay = "@viber/pay";

const map = mapOf(
  [
    box("Account", "accounts", { pkg: core }),
    box("Message", "messages", { pkg: core }),
    box("ViberPlus", "plus", { pkg: plus }),
    box("Wallet", "pay", { pkg: pay }),
  ],
  [
    ["sentBy", "Message", "Account"],
    ["plusOf", "ViberPlus", "Account"],
    ["seesReadReceiptsOf", "ViberPlus", "Message"],
    ["walletOf", "Wallet", "Account"],
  ],
  [
    ["accounts", core],
    ["messages", core],
    ["plus", plus],
    ["pay", pay],
  ],
);

describe("summarizeArrows", () => {
  it("draws one arrow for each pair of packages, with the links it stands for", () => {
    expect(summarizeArrows(map, new Set([core, plus, pay]))).toEqual([
      { from: plus, to: core, links: ["plusOf", "seesReadReceiptsOf"] },
      { from: pay, to: core, links: ["walletOf"] },
    ]);
  });

  it("keeps a pair whose one package is open, and drops a pair of two open packages", () => {
    expect(summarizeArrows(map, new Set([pay]))).toEqual([
      { from: pay, to: core, links: ["walletOf"] },
    ]);
  });
});

describe("findHub", () => {
  const ownAll = { ...map, packages: map.packages.map((p) => ({ ...p, own: true })) };

  it("finds the package that the most other packages link to", () => {
    expect(findHub(ownAll)).toBe(core);
  });

  it("finds none when no package has links from two others", () => {
    const fewer = { ...ownAll, arrows: ownAll.arrows.filter((a) => a.name !== "walletOf") };
    expect(findHub(fewer)).toBeUndefined();
  });
});
