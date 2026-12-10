// Edits, live updates and the app's own state. Every edit sends the version of the files that the
// app last read; the server refuses an edit made against an older one (409), and the app reads the
// package again. After an edit, or when the files change on disk, every query is read again.
import { useQueryClient, type QueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { create } from "zustand";

import type { components } from "./api/schema.gen";

export type Problem = components["schemas"]["Problem"];

type Notice = { readonly kind: "ok" | "error"; readonly text: string };

type UIState = {
  readonly hiddenTags: ReadonlySet<string>;
  /** Whether the side panel shows; remembered in the browser */
  readonly sideOpen: boolean;
  setSideOpen: (open: boolean) => void;
  readonly notice: Notice | null;
  readonly lastProblems: readonly Problem[] | null;
  toggleTag: (tag: string) => void;
  say: (notice: Notice | null) => void;
  setLastProblems: (problems: readonly Problem[] | null) => void;
};

export const useUI = create<UIState>()((set) => ({
  hiddenTags: new Set(),
  sideOpen: localStorage.getItem("of-lang-ui.side") !== "closed",
  setSideOpen: (sideOpen) => {
    localStorage.setItem("of-lang-ui.side", sideOpen ? "open" : "closed");
    set({ sideOpen });
  },
  notice: null,
  lastProblems: null,
  toggleTag: (tag) =>
    set((s) => {
      const next = new Set(s.hiddenTags);
      if (next.has(tag)) next.delete(tag);
      else next.add(tag);
      return { hiddenTags: next };
    }),
  say: (notice) => set({ notice }),
  setLastProblems: (lastProblems) => set({ lastProblems }),
}));

type EditAnswer = {
  readonly data?: { readonly version: string; readonly problems: readonly Problem[] } | undefined;
  readonly error?: { readonly message: string; readonly problems?: readonly Problem[] } | undefined;
  readonly response: Response;
};

/** Runs an edit, says how it went, and reads everything again. Returns whether it applied. */
export function useEdit(): (what: string, run: () => Promise<EditAnswer>) => Promise<boolean> {
  const queryClient = useQueryClient();
  const say = useUI((s) => s.say);
  const setLastProblems = useUI((s) => s.setLastProblems);
  return async (what, run) => {
    let answer: EditAnswer;
    try {
      answer = await run();
    } catch (e) {
      say({ kind: "error", text: `${what}: ${String(e)}` });
      return false;
    }
    await queryClient.invalidateQueries();
    if (answer.error !== undefined) {
      const why =
        answer.response.status === 409
          ? "the files changed meanwhile; the map is read again, so try again"
          : answer.error.message;
      say({ kind: "error", text: `${what}: ${why}` });
      return false;
    }
    const problems = answer.data?.problems ?? [];
    setLastProblems(problems);
    const errors = problems.filter((p) => p.severity === "error").length;
    say({
      kind: errors > 0 ? "error" : "ok",
      text:
        errors > 0 ? `${what}: done, and the package has ${errors} problem(s)` : `${what}: done`,
    });
    return true;
  };
}

/** Reads everything again each time the files of the package change. */
export function useLiveUpdates(queryClient: QueryClient) {
  useEffect(() => {
    const source = new EventSource("/api/events");
    source.addEventListener("changed", () => {
      void queryClient.invalidateQueries();
    });
    return () => source.close();
  }, [queryClient]);
}
