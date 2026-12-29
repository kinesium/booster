import { useEffect, useRef } from "react";
import type { Core, SyncBlock } from "./core";
import { blockKey } from "./sync";

interface Shown {
  core: Pick<Core, "syncShown" | "syncOpened">;
  /** What blocks the sync. */
  block: SyncBlock | undefined;
  /** The Operator opened the sync, or the list with its line on it. */
  isOpen: boolean;
}

/**
 * Says to the core what the Operator has of the sync before them. A block, as
 * soon as the window has the focus: also while it waits behind a question, for
 * the desktop then says nothing of it. And that they opened it, which asks how
 * it stands now, so the core asks the remote.
 */
export function useSyncShown({ core, block, isOpen }: Shown): void {
  useEffect(() => {
    if (isOpen) core.syncOpened().catch(() => {}); // the next sync comes by itself
  }, [core, isOpen]);

  const now = useRef(block);
  now.current = block;
  const key = block && !block.shown ? blockKey(block) : null;
  useEffect(() => {
    if (key === null) return;
    const say = () => {
      if (document.hasFocus()) core.syncShown(now.current!).catch(() => {}); // the desktop says it then
    };
    say();
    window.addEventListener("focus", say);
    return () => window.removeEventListener("focus", say);
  }, [core, key]);
}
