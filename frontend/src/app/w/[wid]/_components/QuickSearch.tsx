"use client";

import { SearchIcon } from "lucide-react";
import { useRouter } from "next/navigation";
import { useEffect, useLayoutEffect, useState, useSyncExternalStore } from "react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogTitle } from "@/components/ui/dialog";
import { useWorkspace } from "@/features/workspace/WorkspaceProvider";
import { useListWorkspaces } from "@/lib/api/generated/workspaces/workspaces";
import { cn } from "@/lib/utils";
import { workspaceNav } from "./navigation";

type Result = { href: string; label: string; kind: "Page" | "Workspace" };

const noSubscription = () => () => {};

/** Jump to a page or another workspace. Opens with ⌘K / Ctrl+K. */
export function QuickSearch() {
  const { workspace } = useWorkspace();
  const { data: workspaces = [] } = useListWorkspaces();
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [selected, setSelected] = useState(0);
  const isMac = useSyncExternalStore(
    noSubscription,
    () => /Mac|iPhone|iPad/.test(navigator.userAgent),
    () => true,
  );

  // Next keeps visited pages mounted but hidden; close so it isn't open on return.
  useLayoutEffect(() => () => setOpen(false), []);

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      // `code`, not `key`: the shortcut must also work on a Thai keyboard layout.
      if ((e.metaKey || e.ctrlKey) && e.code === "KeyK") {
        e.preventDefault();
        setQuery("");
        setSelected(0);
        setOpen((v) => !v);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, []);

  const base = `/w/${workspace.id}`;
  const pages: Result[] = [
    ...workspaceNav(workspace.id)
      .main.filter((item) => !item.soon)
      .map((item) => ({ href: item.href, label: item.label, kind: "Page" as const })),
    { href: `${base}/settings/members`, label: "Settings: Members", kind: "Page" },
    { href: `${base}/settings/general`, label: "Settings: General", kind: "Page" },
  ];
  const others: Result[] = workspaces
    .filter((w) => w.id !== workspace.id)
    .map((w) => ({ href: `/w/${w.id}`, label: w.name, kind: "Workspace" }));
  const needle = query.trim().toLocaleLowerCase();
  const results = [...pages, ...others].filter((r) => r.label.toLocaleLowerCase().includes(needle));

  const show = () => {
    setQuery("");
    setSelected(0);
    setOpen(true);
  };
  const go = (result: Result) => {
    setOpen(false);
    router.push(result.href);
  };

  return (
    <>
      <button
        type="button"
        onClick={show}
        className="hidden h-(--control-sm) w-80 cursor-pointer items-center gap-2 rounded-full border bg-surface px-4 text-sm text-muted-foreground outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 sm:flex"
      >
        <SearchIcon className="size-4 shrink-0" />
        <span className="flex-1 truncate text-left">Search pages and workspaces</span>
        <kbd className="rounded-sm border bg-card px-1.5 font-sans text-xs">{isMac ? "⌘K" : "Ctrl K"}</kbd>
      </button>
      <Button variant="ghost" size="icon-sm" className="sm:hidden" onClick={show} aria-label="Search">
        <SearchIcon className="size-4.5" />
      </Button>

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent showCloseButton={false} className="top-24 translate-y-0 gap-2 rounded-xl p-2 sm:px-2">
          <DialogTitle className="sr-only">Search pages and workspaces</DialogTitle>
          <input
            autoFocus
            role="combobox"
            aria-expanded
            aria-controls="quick-search-results"
            aria-activedescendant={results[selected] ? `quick-search-${selected}` : undefined}
            aria-label="Search pages and workspaces"
            placeholder="Search pages and workspaces"
            className="h-(--control-md) w-full border-b bg-transparent px-3 text-(length:--type-field) outline-none sm:text-sm placeholder:text-muted-foreground"
            value={query}
            onChange={(e) => {
              setQuery(e.target.value);
              setSelected(0);
            }}
            onKeyDown={(e) => {
              if (e.nativeEvent.isComposing) return;
              if (e.key === "ArrowDown" || e.key === "ArrowUp") {
                e.preventDefault();
                const step = e.key === "ArrowDown" ? 1 : -1;
                if (results.length) setSelected((i) => (i + step + results.length) % results.length);
              } else if (e.key === "Enter" && results[selected]) {
                e.preventDefault();
                go(results[selected]);
              }
            }}
          />
          <ul id="quick-search-results" role="listbox" className="max-h-72 overflow-y-auto">
            {results.map((r, i) => (
              <li
                key={`${r.kind}-${r.label}-${r.href}`}
                id={`quick-search-${i}`}
                role="option"
                aria-selected={i === selected}
                onMouseMove={() => setSelected(i)}
                onClick={() => go(r)}
                className={cn("flex cursor-pointer items-center gap-3 rounded-md px-3 py-2 text-sm", i === selected && "bg-accent")}
              >
                <span className="flex-1 truncate">{r.label}</span>
                <span className="text-xs text-muted-foreground">{r.kind}</span>
              </li>
            ))}
          </ul>
          {!results.length && <p className="px-3 py-4 text-sm text-muted-foreground">Nothing matches “{query}”</p>}
        </DialogContent>
      </Dialog>
    </>
  );
}
