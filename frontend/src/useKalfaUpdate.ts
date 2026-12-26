import { useCallback, useState } from "react";
import type { Core } from "./core";
import { waitingInstall } from "./kalfa";
import type { KalfaUpdate } from "./sync";
import { messageOf } from "./usePlan";

export interface Updating {
  /** What its face in the island says, while that stands: that it goes on, until the Operator closes it, and again what came of it. */
  update: KalfaUpdate | null;
  start(): void;
  /** Its face leaves. An update that runs goes on in the core. */
  leave(): void;
}

/** The update of kalfa at a click in this window. */
export function useKalfaUpdate(core: Pick<Core, "updateKalfa">): Updating {
  const [update, setUpdate] = useState<KalfaUpdate | null>(null);
  const start = useCallback(() => {
    setUpdate({ is: "runs" });
    core.updateKalfa().then(
      ({ harnesses }) => setUpdate({ is: "done", settings: waitingInstall(harnesses).length > 0 }),
      (e: unknown) => setUpdate({ is: "refused", why: messageOf(e) }),
    );
  }, [core]);
  return { update, start, leave: useCallback(() => setUpdate(null), []) };
}
