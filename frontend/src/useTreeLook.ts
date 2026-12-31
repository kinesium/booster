import { useEffect, useMemo, useRef, useState } from "react";
import { restsFrom, restsUnseen, type TreeLook } from "./arrange";
import type { AgentsTree } from "./core";
import type { TreeView } from "./tree";

const nothingTurned: ReadonlySet<string> = new Set();

interface OnScreen {
  /** Also while the Board or the Overview covers it. */
  groupOfRoom?: string;
  agentOnScreen?: string;
}

export interface TreeLookState {
  look: TreeLook;
  onTurned(groups: ReadonlySet<string>): void;
  onFoot(open: boolean): void;
}

export function useTreeLook(tree: AgentsTree | null, view: TreeView | null, { groupOfRoom, agentOnScreen }: OnScreen, opening: ReadonlySet<string>): TreeLookState {
  const [{ lastOnScreen, turnedByHand }, setOpen] = useState<Pick<TreeLook, "lastOnScreen" | "turnedByHand">>({ turnedByHand: nothingTurned });
  const [footOpen, setFootOpen] = useState(false);
  if (view && groupOfRoom !== undefined && groupOfRoom !== lastOnScreen) setOpen({ lastOnScreen: groupOfRoom, turnedByHand: nothingTurned });
  const seen = useRef(new Map<string, number>());
  const from = useMemo(() => (tree && view ? restsUnseen(restsFrom(tree, view, opening), view, seen.current, Date.now()) : new Map<string, number>()), [tree, view, opening]);
  const resting = useThosePast(from);
  const look = useMemo(() => ({ lastOnScreen, turnedByHand, agentOnScreen, resting, footOpen }), [lastOnScreen, turnedByHand, agentOnScreen, resting, footOpen]);
  return { look, onTurned: (groups) => setOpen({ lastOnScreen, turnedByHand: groups }), onFoot: setFootOpen };
}

/** Draws again only when the next time comes, so that a window at rest draws nothing. */
function useThosePast(times: ReadonlyMap<string, number>): ReadonlySet<string> {
  const [readAt, setReadAt] = useState(0);
  useEffect(() => {
    const next = Math.min(...[...times.values()].filter((at) => at > Date.now()));
    if (!Number.isFinite(next)) return;
    const timer = setTimeout(() => setReadAt(Date.now()), next - Date.now());
    return () => clearTimeout(timer);
  }, [times, readAt]);
  return useMemo(() => new Set([...times].filter(([, at]) => at <= Date.now()).map(([key]) => key)), [times, readAt]);
}
