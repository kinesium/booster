import { useEffect, useRef } from "react";
import type { Core, SyncBlock } from "./core";
import { blockKey } from "./sync";

/**
 * Says to the core that the Operator has what blocks the sync before them, as
 * soon as the window has the focus: also while it waits behind a question, for
 * the desktop then says nothing of it.
 */
export function useSyncShown(core: Pick<Core, "syncShown">, block: SyncBlock | undefined): void {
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
