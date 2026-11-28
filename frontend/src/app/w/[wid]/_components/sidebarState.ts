import { useSyncExternalStore } from "react";

// Whether the desktop sidebar is collapsed, remembered per browser.
const KEY = "rentique:sidebar-collapsed";
const listeners = new Set<() => void>();
let current: boolean | undefined;

function read() {
  if (current === undefined) {
    try {
      current = window.localStorage.getItem(KEY) === "1";
    } catch {
      current = false; // storage blocked: the choice lasts until reload
    }
  }
  return current;
}

function toggle() {
  current = !read();
  try {
    window.localStorage.setItem(KEY, current ? "1" : "0");
  } catch {}
  listeners.forEach((notify) => notify());
}

function subscribe(notify: () => void) {
  listeners.add(notify);
  return () => {
    listeners.delete(notify);
  };
}

export function useSidebarCollapsed() {
  const collapsed = useSyncExternalStore(subscribe, read, () => false);
  return [collapsed, toggle] as const;
}
