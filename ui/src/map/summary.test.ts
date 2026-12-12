import { describe, expect, it } from "vitest";

import { box, mapOf } from "./fixture.test-helpers";
import { summarizeArrows } from "./summary";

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
