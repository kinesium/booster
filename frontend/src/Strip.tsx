import { Copy, Minus, Square, X, type LucideIcon } from "lucide-react";
import type { MouseEvent, ReactNode } from "react";
import type { WindowFrame, WindowKey } from "./frame";
import { keepFocus } from "./input";
import type { Platform } from "./platform";
import { useLook } from "./useLook";

/** What the window can do to itself. */
export type WindowActions = Pick<Platform, "minimize" | "toggleMaximize" | "close" | "windowMenu">;

export interface VersionSign {
  short: string;
  tip: string;
  onOpen(): void;
}

interface Props {
  name: string;
  frame: WindowFrame;
  actions: WindowActions;
  island: ReactNode;
  ways: ReactNode;
  version?: VersionSign;
  /** A new version of booster, whose number stands beside the name. */
  update?: { number: string; onOpen(): void };
  /** The buttons at the right end. */
  children: ReactNode;
}

/** The room between the system's own buttons and booster's mark, in px. */
const besideKeys = 16;

/**
 * The strip along the top of the window: booster's mark, the island in the
 * middle, and the buttons at the right. Between them it is the window's title
 * bar: it drags the window, and a double click and a right click do there what
 * the desktop has for a title bar. Where the page draws the frame, the window's
 * own buttons stand at the ends that the desktop names.
 */
export function Strip({ name, frame, actions, island, ways, version, update, children }: Props) {
  const look = useLook(frame);
  const onGround = (ev: MouseEvent) => look.own && !(ev.target as Element).closest("button");
  return (
    <header
      className="window-strip"
      onMouseDown={keepFocus}
      onDoubleClick={(ev) => {
        if (!onGround(ev)) return;
        if (look.doubleClick === "minimize") actions.minimize();
        else if (look.doubleClick !== "none") actions.toggleMaximize();
      }}
      onContextMenu={(ev) => {
        if (!onGround(ev)) return;
        ev.preventDefault();
        actions.windowMenu();
      }}
    >
      <div className="start on-glass" style={look.systemKeys ? { paddingLeft: look.systemKeys + besideKeys } : undefined}>
        <WindowKeys keys={look.left} maximized={look.maximized} actions={actions} />
        <span className="home">
          <i className="mark" aria-hidden="true" title={version?.tip} />
          {version ? (
            <button className="this-version" type="button" title={version.tip} onClick={version.onOpen}>
              <span className="name">{name}</span>
              <span className="version">{version.short}</span>
            </button>
          ) : (
            <span className="name">{name}</span>
          )}
          {update && (
            <button className="new-version" type="button" title={`booster ${update.number} is here`} onClick={update.onOpen}>
              {update.number}
            </button>
          )}
        </span>
        {ways}
      </div>
      {island}
      <div className="end on-glass">
        {children}
        <WindowKeys keys={look.right} maximized={look.maximized} actions={actions} />
      </div>
    </header>
  );
}

/** The window's own buttons at one end of the strip. */
function WindowKeys({ keys, maximized, actions }: { keys?: WindowKey[]; maximized: boolean; actions: WindowActions }) {
  if (!keys || keys.length === 0) return null;
  const all: Record<WindowKey, { title: string; Icon: LucideIcon; run(): void }> = {
    minimize: { title: "Minimize", Icon: Minus, run: actions.minimize },
    maximize: maximized ? { title: "Restore", Icon: Copy, run: actions.toggleMaximize } : { title: "Maximize", Icon: Square, run: actions.toggleMaximize },
    close: { title: "Close", Icon: X, run: actions.close },
  };
  return (
    <div className="window-keys">
      {keys.map((k) => {
        const { title, Icon, run } = all[k];
        return (
          <button key={k} type="button" className={k} title={title} onClick={run}>
            <Icon />
            <span className="visually-hidden">{title}</span>
          </button>
        );
      })}
    </div>
  );
}
