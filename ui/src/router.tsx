import { createRootRoute, createRoute, createRouter, Outlet } from "@tanstack/react-router";

import { AppPage, TABS, type AppSearch } from "./app-page";

const rootRoute = createRootRoute({ component: Outlet });

// Reads the view from the URL, dropping anything that is not part of it.
function readSearch(raw: Record<string, unknown>): AppSearch {
  const text = (v: unknown) => (typeof v === "string" && v !== "" ? v : undefined);
  const s = text(raw["s"]);
  const sel = text(raw["sel"]);
  const group = text(raw["group"]);
  const tab = TABS.find((t) => t === raw["tab"]);
  const open = Array.isArray(raw["open"])
    ? raw["open"].filter((v): v is string => typeof v === "string" && v !== "")
    : [];
  return {
    ...(s !== undefined ? { s } : {}),
    ...(sel !== undefined ? { sel } : {}),
    ...(group !== undefined ? { group } : {}),
    ...(tab !== undefined ? { tab } : {}),
    ...(raw["arrows"] === "all" ? { arrows: "all" as const } : {}),
    ...(raw["view"] === "hex" || raw["view"] === "hex-2.5d" ? { view: raw["view"] } : {}),
    ...(open.length > 0 ? { open } : {}),
  };
}

const appRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  validateSearch: readSearch,
  component: AppPage,
});

export const router = createRouter({
  routeTree: rootRoute.addChildren([appRoute]),
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
