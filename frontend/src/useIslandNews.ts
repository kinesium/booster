import { useCallback, useEffect, useReducer, useRef, useState, type RefObject } from "react";
import type { Feed, SyncBlock } from "./core";
import { askKey, leaveNews, noNews, takeNews, type At, type News, type Question, type Word } from "./islandNews";
import { lightPath } from "./islandPlace";
import { runLight } from "./motion";
import type { Rising } from "./useTreeMotion";

/** What the island shows by itself now, and how it leaves. */
export interface IslandNews {
  ask: Question | null;
  /** How many questions wait behind that one. */
  more: number;
  /** What blocks the memory sync has its turn. */
  block: boolean;
  word: Word | null;
  leave(): void;
}

interface Of extends Required<Omit<At, "first">> {
  feed: Feed | null;
  /** What blocks the memory sync. */
  block: SyncBlock | undefined;
  /** Where the lights run. */
  lights: RefObject<SVGSVGElement>;
  pill: RefObject<HTMLElement>;
  /** The map covers the window: a question's light runs on it, from its box to the bead. */
  onMap: boolean;
  asking: Rising;
  /** The lights of sessions whose work is over, on their way up in the tree. */
  rising: Rising;
}

type Change = { do: "take"; feed: Feed; block: SyncBlock | undefined; at: At } | { do: "leave" };

const change = (n: News, c: Change): News => (c.do === "leave" ? leaveNews(n) : takeNews(n, c.feed, c.block, c.at));

/**
 * What comes to the island. The light of a question runs from its row in the
 * tree to the island first, and the island opens at its end; that of finished
 * work goes up in the tree first. One with no row on the screen opens it at
 * once, and so does what blocks the sync, whose sign stands beside it.
 */
export function useIslandNews({ feed, block, shown, looksAtSync, busy, onMap, lights, pill, rising, asking }: Of): IslandNews {
  const [news, dispatch] = useReducer(change, noNews);
  const first = useRef(true);
  useEffect(() => {
    if (!feed) return;
    dispatch({ do: "take", feed, block, at: { shown, looksAtSync, busy, first: first.current } });
    first.current = false;
  }, [feed, block, shown, looksAtSync, busy]);

  const front = news.asks[0];
  const question = front && "session" in front ? front : undefined;
  const word = front ? undefined : news.words[0];
  const key = front ? askKey(front) : (word?.key ?? null);
  /** The question or the word whose light has come. */
  const [come, setCome] = useState<string | null>(null);
  const waits = !busy && key !== null && come !== key;
  useEffect(() => {
    if (!waits) return;
    let alive = true;
    const onItsWay = (question ? asking.get(question.session) : word && rising.get(word.session.id)) ?? Promise.resolve();
    const light = question && !onMap ? lightOf(question.session, lights.current, pill.current) : onItsWay;
    void light.finally(() => alive && setCome(key));
    return () => {
      alive = false;
    };
  }, [waits, key]);

  const isIn = !busy && come === key;
  return {
    ask: (isIn && question) || null,
    more: news.asks.slice(1).filter((a) => "session" in a).length,
    block: isIn && !!front && !question,
    word: (isIn && word) || null,
    leave: useCallback(() => dispatch({ do: "leave" }), []),
  };
}

/** Runs the light of a session's question from its row to the island, where the window shows the row. */
async function lightOf(session: string, lights: SVGSVGElement | null, pill: HTMLElement | null): Promise<void> {
  const row = document.querySelector(`.agents-tool [data-session="${CSS.escape(session)}"]`);
  const list = row?.closest(".scroll");
  const well = document.querySelector(".well");
  if (!row || !list || !well || !lights || !pill) return;
  const radius = parseFloat(getComputedStyle(well).borderTopLeftRadius) || 0;
  const { x, y, width, height } = well.getBoundingClientRect();
  const d = lightPath(row.getBoundingClientRect(), list.getBoundingClientRect(), { x, y, width, height, radius }, pill.getBoundingClientRect());
  if (d) await runLight(lights, d);
}
