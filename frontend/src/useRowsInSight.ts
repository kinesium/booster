import { useEffect, type RefObject } from "react";
import type { Core } from "./core";

const lookEvery = 60_000;

export function rowsIn(root: HTMLElement): string[] {
  const sight = (root.closest(".scroll") ?? root).getBoundingClientRect();
  return [...root.querySelectorAll<HTMLElement>(".gr[data-session]")].flatMap((row) => {
    const { top, bottom } = row.getBoundingClientRect();
    return bottom > sight.top && top < sight.bottom ? [row.dataset.session!] : [];
  });
}

/** Tells the core which rows of the tree the Operator sees, each minute and when other groups open, while its window is in sight and nothing covers the tree. */
export function useRowsInSight(core: Core, root: RefObject<HTMLElement | null>, covered: boolean, open: string): void {
  useEffect(() => {
    if (covered) return;
    const tell = () => {
      if (!root.current || document.visibilityState !== "visible") return;
      const rows = rowsIn(root.current);
      if (rows.length > 0) core.seesRows(rows).catch(() => {});
    };
    tell();
    const timer = setInterval(tell, lookEvery);
    document.addEventListener("visibilitychange", tell);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", tell);
    };
  }, [core, root, covered, open]);
}
