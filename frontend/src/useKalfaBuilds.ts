import { useCallback, useState } from "react";
import type { Core, KalfaBuildNews, KalfaBuildsView } from "./core";
import type { BackClick } from "./kalfaBuilds";
import { messageOf } from "./usePlan";

export interface KalfaBuildsHere {
  view: KalfaBuildsView | null;
  take(view: KalfaBuildsView): void;
  back: BackClick;
  goBack(): void;
  told(news: KalfaBuildNews): void;
}

export function useKalfaBuilds(core: Pick<Core, "kalfaBack" | "kalfaBuildShown">): KalfaBuildsHere {
  const [view, take] = useState<KalfaBuildsView | null>(null);
  const [back, setBack] = useState<BackClick>(null);
  const goBack = useCallback(() => {
    setBack({ is: "runs" });
    core.kalfaBack().then(
      () => setBack(null),
      (e: unknown) => setBack({ is: "refused", why: messageOf(e) }),
    );
  }, [core]);
  const told = useCallback((news: KalfaBuildNews) => void core.kalfaBuildShown(news).catch(() => {}), [core]);
  return { view, take, back, goBack, told };
}
