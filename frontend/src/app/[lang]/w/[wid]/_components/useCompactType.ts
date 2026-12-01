import { useLayoutEffect } from "react";

/** Switches the whole page to the smaller workspace sizes (see globals.css)
 *  while the caller is on screen. */
export function useCompactType() {
  useLayoutEffect(() => {
    const root = document.documentElement;
    root.dataset.type = "compact";
    return () => {
      delete root.dataset.type;
    };
  }, []);
}
