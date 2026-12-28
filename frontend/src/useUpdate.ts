import { useCallback, useEffect, useRef, useState } from "react";
import type { Core, UpdateView, UpdateWay, VersionNews } from "./core";
import { askedAfter, askedNow, isAnother, type UpdateAsked } from "./update";
import { messageOf } from "./usePlan";

export interface Update {
  /** None before the core said it, and none for the page of a version that another one took the place of. */
  view: UpdateView | null;
  /** The click in this window that the island tells of. */
  asked: UpdateAsked | null;
  start(way: UpdateWay): void;
  /** Its face leaves. An update that runs goes on in the core. */
  leave(): void;
  /** The Operator had the news before them. */
  told(news: VersionNews): void;
  /** They asked for another version, so its window opens as soon as nothing is lost by it. */
  wanted(): boolean;
}

/** The core does not answer for a moment while another version takes its place. After this long it is lost, in ms. */
const takeoverTime = 10_000;

/** The versions of booster, and the click that changes them. */
export function useUpdate(core: Pick<Core, "changeVersion" | "updateShown">, view: UpdateView | null, connected: boolean): Update {
  const first = useRef<UpdateView | null>(null);
  first.current ??= view;
  const isOld = !!view && isAnother(first.current!, view);
  const [asked, setAsked] = useState<UpdateAsked | null>(null);
  const wanted = useRef(false);
  /** The core said last that a version takes over. */
  const went = useRef(false);
  const start = useCallback(
    (way: UpdateWay) => {
      const click = askedNow(way, view);
      wanted.current = true;
      setAsked(click);
      core.changeVersion(way).catch((e: unknown) => {
        wanted.current = false;
        setAsked({ ...click, fault: messageOf(e) });
      });
    },
    [core, view],
  );
  useEffect(() => {
    if (!view) return;
    setAsked((a) => a && askedAfter(a, view));
    if (went.current && !view.goes && !isOld) wanted.current = false; // it came to nothing
    went.current = !!view.goes;
  }, [view, isOld]);
  useEffect(() => {
    if (!asked || connected) return;
    const lost = setTimeout(() => setAsked(null), takeoverTime);
    return () => clearTimeout(lost);
  }, [asked, connected]);
  return {
    view: isOld ? null : view,
    asked: isOld ? null : asked,
    start,
    leave: useCallback(() => setAsked(null), []),
    told: useCallback((news: VersionNews) => void core.updateShown(news).catch(() => {}), [core]), // the next window tells it
    wanted: useCallback(() => wanted.current, []),
  };
}
