/** The tabs of the Desk whose agent has not begun: each keeps its own words and folder until it begins or is closed. No DOM, no React. */

import type { AgentKind, DeskFolder } from "./core";
import { afterClose } from "./model";

export interface NewTab {
  key: string;
  text: string;
  /** null before the Operator chose. */
  kind: AgentKind | null;
  folder: DeskFolder | null;
  /** Why the last start did not work. */
  fault: string;
  /** Its words are on their way; id is their session's, once the core made it. */
  sent: { id?: string } | null;
}

export interface NewTabs {
  list: readonly NewTab[];
  /** The one that the prompt bar shows. */
  at: string;
  made: number;
}

export const noNewTabs: NewTabs = { list: [], at: "", made: 0 };

const nextKey = (t: NewTabs) => `new-${t.made}`;
const empty = (key: string, kind: AgentKind | null): NewTab => ({ key, text: "", kind, folder: null, fault: "", sent: null });
const added = (t: NewTabs, tab: NewTab): NewTabs => ({ list: [...t.list, tab], at: tab.key, made: t.made + 1 });

/** The one that the prompt bar shows. With none there it is an empty one, which stays only once the Operator writes in it or opens another. */
export function newTabAt(t: NewTabs, kind: AgentKind | null): NewTab {
  return t.list.find((n) => n.key === t.at) ?? t.list[t.list.length - 1] ?? empty(nextKey(t), kind);
}

export function changedTab(t: NewTabs, key: string, change: Partial<NewTab>): NewTabs {
  return { ...t, list: t.list.map((n) => (n.key === key ? { ...n, ...change } : n)) };
}

/** What the Operator does in the prompt bar, which makes the empty one stay. */
export function editedTab(t: NewTabs, kind: AgentKind | null, key: string, change: Partial<NewTab>): NewTabs {
  const kept = t.list.length === 0 && key === nextKey(t) ? added(t, empty(key, kind)) : t;
  return changedTab(kept, key, change);
}

/** One more at the end, also beside an empty one on the screen. */
export function openedTab(t: NewTabs, atBar: boolean, kind: AgentKind | null, folder: DeskFolder | null = null): NewTabs {
  const kept = atBar && t.list.length === 0 ? added(t, empty(nextKey(t), kind)) : t;
  return added(kept, { ...empty(nextKey(kept), kind), folder });
}

export function droppedTab(t: NewTabs, key: string): NewTabs {
  const list = t.list.filter((n) => n.key !== key);
  const keys = (of: readonly NewTab[]) => of.map((n) => n.key);
  return { ...t, list, at: afterClose(keys(t.list), keys(list), t.at) ?? "" };
}

/** What the row calls it: the first line of its words. */
export function newTabName(n: NewTab, empty = "New tab"): string {
  return n.text.trim().split("\n")[0] || empty;
}
