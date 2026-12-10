import { createRootRoute, createRoute, createRouter, Outlet } from "@tanstack/react-router";

import { PackagePage } from "./package-page";

const rootRoute = createRootRoute({ component: Outlet });

const packageRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  component: PackagePage,
});

export const router = createRouter({
  routeTree: rootRoute.addChildren([packageRoute]),
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
