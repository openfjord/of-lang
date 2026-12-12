// The one page of the app: a bar on top, the map, and the side panel. The stylesheet, the
// selected definition or group and the open tab are in the URL, so a link opens the same view.
import { Tabs } from "@base-ui/react/tabs";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate, useSearch } from "@tanstack/react-router";

import { api } from "./api/client";
import { useLiveUpdates, useUI } from "./edit";
import { HexView } from "./map/hex-view";
import { MapView } from "./map/map-view";
import {
  AddPanel,
  DefinitionPanel,
  GroupPanel,
  ProblemsPanel,
  StylesheetPanel,
  usePinning,
} from "./panels";

export type Tab = "selected" | "stylesheet" | "add" | "problems";

export const TABS: readonly Tab[] = ["selected", "stylesheet", "add", "problems"];

export type AppSearch = {
  readonly s?: string;
  readonly sel?: string;
  /** The package or folder selected on the hexagon map when zoomed out (see map/groups.ts) */
  readonly group?: string;
  readonly tab?: Tab;
  readonly arrows?: "all";
  /** The map on hexagons, a prototype, instead of the map of boxes: flat, or in 2.5D */
  readonly view?: "hex" | "hex-2.5d";
  /** The packages drawn open; every other package is a closed card with its README */
  readonly open?: readonly string[];
};

export function AppPage() {
  const search = useSearch({ from: "/" });
  const navigate = useNavigate({ from: "/" });
  const queryClient = useQueryClient();
  useLiveUpdates(queryClient);
  const { hiddenTags, toggleTag, notice, say, sideOpen, setSideOpen } = useUI();

  const stylesheet = search.s ?? "default";
  const pkg = api.useQuery("get", "/package");
  const map = api.useQuery("get", "/maps/{stylesheet}", {
    params: { path: { stylesheet } },
  });
  const problems = api.useQuery("get", "/problems");
  const version = pkg.data?.version ?? "";
  const listed = pkg.data?.stylesheets.some((x) => x.name === stylesheet) ?? false;
  const pin = usePinning(stylesheet, version, listed);

  // Changes the view; a key set to undefined leaves the URL.
  const go = (next: { [K in keyof AppSearch]?: AppSearch[K] | undefined }) =>
    void navigate({
      search: (prev: AppSearch) =>
        Object.fromEntries(
          Object.entries({ ...prev, ...next }).filter(([, v]) => v !== undefined),
        ) as AppSearch,
    });
  // A definition and a group are never selected together.
  const select = (name: string | undefined) =>
    go({ sel: name, group: undefined, tab: name === undefined ? search.tab : "selected" });
  const selectGroup = (key: string | undefined) =>
    go({ group: key, sel: undefined, tab: key === undefined ? search.tab : "selected" });

  if (pkg.error || map.error) {
    return (
      <main className="page">
        <h1>of-lang ui</h1>
        <p>
          {map.error ? `There is no stylesheet ${stylesheet}. ` : "The package could not be read. "}
          <button className="link" onClick={() => go({ s: undefined })}>
            Open the default map
          </button>
        </p>
      </main>
    );
  }
  if (pkg.data === undefined || map.data === undefined) {
    return <main className="page muted">Reading the package…</main>;
  }

  const p = pkg.data;
  const m = map.data;
  const errors = (problems.data?.problems ?? []).filter((x) => x.severity === "error").length;
  const closed = new Set(
    m.packages.map((x) => x.name).filter((name) => !(search.open ?? []).includes(name)),
  );
  const tab: Tab =
    search.tab ??
    (search.sel !== undefined || search.group !== undefined ? "selected" : "stylesheet");

  return (
    <div className="app">
      <header className="bar">
        <strong className="mono">{p.name}</strong>
        <span className="muted">{p.packageVersion}</span>
        <label className="picker">
          Stylesheet{" "}
          <select
            value={stylesheet}
            onChange={(e) => go({ s: e.target.value === "default" ? undefined : e.target.value })}
          >
            {!p.stylesheets.some((s) => s.name === "default") && (
              <option value="default">default map</option>
            )}
            {p.stylesheets.map((s) => (
              <option key={s.name} value={s.name}>
                {s.title}
              </option>
            ))}
          </select>
        </label>
        {m.tags.length > 0 && (
          <span className="tags">
            {m.tags.map((t) => (
              <label key={t.name} className="tag-switch" title={t.description}>
                <input
                  type="checkbox"
                  checked={!hiddenTags.has(t.name)}
                  onChange={() => toggleTag(t.name)}
                />
                {t.name}
              </label>
            ))}
          </span>
        )}
        <label className="tag-switch" title="Draw every arrow, not only the selected box's">
          <input
            type="checkbox"
            checked={search.arrows === "all"}
            onChange={(e) => go({ arrows: e.target.checked ? "all" : undefined })}
          />
          all arrows
        </label>
        <label className="tag-switch" title="Show the map on hexagons, a prototype">
          <input
            type="checkbox"
            checked={search.view !== undefined}
            onChange={(e) => go({ view: e.target.checked ? "hex" : undefined })}
          />
          hexagons
        </label>
        {search.view !== undefined && (
          <label
            className="tag-switch"
            title="Show the hexagons in perspective, raise the cells at the ends of the arrows, and draw arrows as arcs"
          >
            <input
              type="checkbox"
              checked={search.view === "hex-2.5d"}
              onChange={(e) => go({ view: e.target.checked ? "hex-2.5d" : "hex" })}
            />
            2.5D
          </label>
        )}
        <span className="spacer" />
        {notice !== null && (
          <span className={`notice ${notice.kind}`}>
            {notice.text}
            <button className="link" onClick={() => say(null)}>
              ×
            </button>
          </span>
        )}
        <button
          className={errors > 0 ? "badge error" : "badge"}
          onClick={() => {
            setSideOpen(true);
            go({ tab: "problems" });
          }}
        >
          {errors > 0 ? `${errors} problem${errors === 1 ? "" : "s"}` : "no problems"}
        </button>
        <button
          className="side-toggle"
          title={sideOpen ? "Close the side panel" : "Open the side panel"}
          aria-pressed={sideOpen}
          onClick={() => setSideOpen(!sideOpen)}
        >
          {sideOpen ? "Hide panel" : "Show panel"}
        </button>
      </header>
      <main className={sideOpen ? "main" : "main side-closed"}>
        {search.view !== undefined ? (
          <HexView
            key={search.view}
            depth={search.view === "hex-2.5d"}
            map={m}
            selected={search.sel}
            hiddenTags={hiddenTags}
            showAllArrows={search.arrows === "all"}
            onSelect={select}
            group={search.group}
            onGroup={selectGroup}
          />
        ) : (
          <MapView
            map={m}
            selected={search.sel}
            hiddenTags={hiddenTags}
            showAllArrows={search.arrows === "all"}
            onSelect={select}
            onPin={(name, at) => void pin(name, at)}
            closed={closed}
            onTogglePackage={(name) => {
              const open = search.open ?? [];
              const next = open.includes(name) ? open.filter((n) => n !== name) : [...open, name];
              go({ open: next.length > 0 ? next : undefined });
            }}
            onOpenPackages={(names) =>
              go({ open: [...new Set([...(search.open ?? []), ...names])] })
            }
          />
        )}
        <aside className="side" hidden={!sideOpen}>
          <Tabs.Root
            value={tab}
            onValueChange={(value) => go({ tab: TABS.find((t) => t === value) })}
          >
            <Tabs.List className="tabs">
              <Tabs.Tab value="selected">Selected</Tabs.Tab>
              <Tabs.Tab value="stylesheet">Stylesheet</Tabs.Tab>
              <Tabs.Tab value="add">Add</Tabs.Tab>
              <Tabs.Tab value="problems">Problems{errors > 0 ? ` (${errors})` : ""}</Tabs.Tab>
            </Tabs.List>
            <Tabs.Panel value="selected">
              {search.group !== undefined && search.view !== undefined ? (
                <GroupPanel
                  key={search.group}
                  groupKey={search.group}
                  map={m}
                  onSelect={select}
                  onGroup={selectGroup}
                />
              ) : search.sel === undefined ? (
                <p className="panel-body muted">
                  Click a box to see its definition and its arrows. Drag a box to pin it in the
                  stylesheet. Drag the background to pan, and scroll to zoom.
                </p>
              ) : (
                <DefinitionPanel
                  key={search.sel}
                  name={search.sel}
                  version={version}
                  stylesheet={stylesheet}
                  map={m}
                  onSelect={select}
                  onUnpin={(name) => void pin(name, null)}
                />
              )}
            </Tabs.Panel>
            <Tabs.Panel value="stylesheet">
              <StylesheetPanel
                exists={listed}
                key={stylesheet}
                name={stylesheet}
                version={version}
                problems={m.problems ?? []}
                onOpen={(name) => go({ s: name === "default" ? undefined : name })}
              />
            </Tabs.Panel>
            <Tabs.Panel value="add">
              <AddPanel
                version={version}
                files={p.files}
                map={m}
                selected={search.sel}
                onSelect={select}
              />
            </Tabs.Panel>
            <Tabs.Panel value="problems">
              <ProblemsPanel onSelect={select} />
            </Tabs.Panel>
          </Tabs.Root>
        </aside>
      </main>
    </div>
  );
}
