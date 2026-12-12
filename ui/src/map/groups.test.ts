import { describe, expect, it } from "vitest";

import { box, mapOf } from "./fixture.test-helpers";
import { describeGroup, groupLevelOf, groupTitleOf, topEntriesOf } from "./groups";

// Two packages: core, with two top-level files and a folder of two files; and pay, with one file.
const map = (() => {
  const files: [string, string][] = [
    ["accounts", "@v/core"],
    ["chats", "@v/core"],
    ["actions/calls", "@v/core"],
    ["actions/chats", "@v/core"],
    ["pay", "@v/pay"],
  ];
  const m = mapOf(
    [
      box("Account", "accounts", { pkg: "@v/core" }),
      box("Chat", "chats", { pkg: "@v/core" }),
      box("Call", "actions/calls", { pkg: "@v/core" }),
      box("Send", "actions/chats", { pkg: "@v/core" }),
      box("Payment", "pay", { pkg: "@v/pay" }),
    ],
    [
      ["chat-account", "Chat", "Account"],
      ["call-account", "Call", "Account"],
      ["send-chat", "Send", "Chat"],
      ["send-call", "Send", "Call"],
      ["payment-account", "Payment", "Account"],
      ["account-payment", "Account", "Payment"],
    ],
    files,
  );
  return { ...m, bands: m.bands.map((b) => ({ ...b, file: `defs/${b.id}.of.yaml` })) };
})();

describe("topEntriesOf", () => {
  it("gives each file its top-level entry under the folders its package's files share", () => {
    const tops = topEntriesOf(map);
    expect(tops.get("accounts")).toEqual({
      key: "@v/core:accounts",
      name: "accounts",
      folder: false,
      fileName: "accounts",
    });
    expect(tops.get("actions/chats")).toEqual({
      key: "@v/core:actions/",
      name: "actions",
      folder: true,
      fileName: "actions/chats",
    });
    expect(tops.get("pay")?.key).toBe("@v/pay:pay");
  });
});

describe("groupLevelOf and groupTitleOf", () => {
  it("tells packages from top-level entries, and names them", () => {
    expect(groupLevelOf("@v/core")).toBe(0);
    expect(groupLevelOf("@v/core:actions/")).toBe(1);
    expect(groupTitleOf("@v/core")).toBe("@v/core");
    expect(groupTitleOf("@v/core:actions/")).toBe("@v/core actions");
  });
});

describe("describeGroup", () => {
  it("counts a package's links to and from other packages", () => {
    const g = describeGroup(map, "@v/core");
    expect(g?.kind).toBe("package");
    expect(g?.files.map((f) => f.name)).toEqual([
      "accounts",
      "actions/calls",
      "actions/chats",
      "chats",
    ]);
    expect(g?.outgoing).toEqual([{ key: "@v/pay", links: 1 }]);
    expect(g?.incoming).toEqual([{ key: "@v/pay", links: 1 }]);
  });

  it("counts a folder's links to other top-level entries, leaving out those inside it", () => {
    const g = describeGroup(map, "@v/core:actions/");
    expect(g?.kind).toBe("folder");
    expect(g?.files).toEqual([
      { name: "actions/calls", definitions: ["Call"] },
      { name: "actions/chats", definitions: ["Send"] },
    ]);
    expect(g?.outgoing).toEqual([
      { key: "@v/core:accounts", links: 1 },
      { key: "@v/core:chats", links: 1 },
    ]);
    expect(g?.incoming).toEqual([]);
  });

  it("is undefined for a group the map does not have", () => {
    expect(describeGroup(map, "@v/none")).toBeUndefined();
  });
});
