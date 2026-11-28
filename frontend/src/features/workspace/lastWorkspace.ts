// Which workspace to open on the next visit. Only a per-browser convenience:
// the id is checked against the user's own list before it's used.
const KEY = "rentique:last-workspace";

export function rememberWorkspace(id: string) {
  try {
    window.localStorage.setItem(KEY, id);
  } catch {
    // Storage can be blocked; we just open the first workspace instead.
  }
}

export function recallWorkspace(): string | null {
  try {
    return window.localStorage.getItem(KEY);
  } catch {
    return null;
  }
}
