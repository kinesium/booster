import { CodeXml, Pause, Play, Terminal, Unplug } from "lucide-react";
import type { RefObject } from "react";
import { keepFocus } from "./input";
import { keyOf } from "./keys";
import { StateMark } from "./StateMark";
import { SyncSign, type SyncAtRest } from "./SyncSign";
import type { Room } from "./ui";

/** The Project's rooms, how many of its agents wait, and how many files its checkout changed. */
export interface Rooms {
  room: Room;
  waiting: number;
  changed: number;
  onRoom(room: Room): void;
}

export interface PauseAtRest {
  still: string;
  onOpen(): void;
  onGoOn(): void;
}

interface Props {
  /** Where the window is: an Agent, a Project, or a place such as the Board. */
  name: string;
  /** What shows there: the session's name, or what the place holds. */
  what: string;
  /** The short id of the session's work; none for a session without one. */
  shortId?: string;
  /** Puts it on the clipboard. */
  onCopy(text: string): void;
  /** The state of the session on the screen; none for a place without one. */
  state?: string;
  /** What more there is to know of the place: its branch, its folder, how many agents work. */
  tip: string;
  /** Opens Switch Project; none in a place that is no Project's. */
  onSwitch?(): void;
  /** The way between the agent and the code; none where there is no code. */
  rooms: Rooms | null;
  /** How many questions and stuck Tasks wait for the Operator, of every Agent and the Desk, and what waits in words. */
  waiting: number;
  waits: string;
  /** Opens For you, the list of them. */
  onForYou(): void;
  /** How this machine stands with the Operator's others; none where there is no other to tell of. */
  sync: SyncAtRest | null;
  pause?: PauseAtRest;
  /** The core does not answer. */
  lost: boolean;
  /** The pill, which the open island grows from. */
  pill?: RefObject<HTMLDivElement>;
}

/**
 * The island at rest: the black pill at the top of the window. It names the place and
 * the session on the screen and leads between the agent and its code. The amber
 * bead after it counts what asks the Operator, and a click opens the list, For you.
 * The sign before it is that of the memory sync.
 * What opens in the island lies over it (OpenIsland.tsx).
 */
export function Island({ name, what, shortId, onCopy, state, tip, onSwitch, rooms, waiting, waits, onForYou, sync, pause, lost, pill }: Props) {
  const says = (
    <>
      {lost ? <Unplug className="lost" /> : state && <StateMark state={state} />}
      <strong>{lost ? "Core lost" : name}</strong>
      {(lost ? name : what) && <span className="what">{lost ? name : what}</span>}
    </>
  );
  return (
    <div className="island-place">
      {sync && <SyncSign {...sync} />}
      <div ref={pill} className="island" role="group" aria-label="Where the window is">
        {onSwitch ? (
          <button className="who" type="button" title={[`Switch Project (${keyOf("switch")})`, tip].filter(Boolean).join("\n")} onClick={onSwitch}>
            {says}
          </button>
        ) : (
          <span className="who" title={tip || undefined}>
            {says}
          </span>
        )}
        {shortId && !lost && (
          <button className="short-id" type="button" title={`Copy ${shortId}. Any agent finds this work by it`} onMouseDown={keepFocus} onClick={() => onCopy(shortId)}>
            {shortId}
          </button>
        )}
        {pause && !lost && <Paused {...pause} />}
        {rooms && <RoomSwitch {...rooms} />}
      </div>
      {waiting > 0 && (
        <button className="bead" type="button" title={`For you: ${waits}\n${keyOf("nextWaiting")} goes to the next question`} onClick={onForYou}>
          {waiting}
        </button>
      )}
    </div>
  );
}

const Paused = ({ still, onOpen, onGoOn }: PauseAtRest) => (
  <span className="paused">
    <button className="says" type="button" title="All work on this machine is paused. A click shows what stands" onMouseDown={keepFocus} onClick={onOpen}>
      <Pause />
      <strong>Paused</strong>
      {still && <span>{still}</span>}
    </button>
    <button className="go-on" type="button" title="Each agent that was stopped goes on, and cards start again" onMouseDown={keepFocus} onClick={onGoOn}>
      <Play />
      Go on
    </button>
  </span>
);

/** The agents' room and the code room, one key apart; the tip of each says what it holds. */
function RoomSwitch({ room, waiting, changed, onRoom }: Rooms) {
  const agents = waiting === 0 ? "" : waiting === 1 ? ": 1 waits for you" : `: ${waiting} wait for you`;
  const code = changed === 0 ? "" : changed === 1 ? ": 1 file changed" : `: ${changed} files changed`;
  return (
    <div className="room-switch" role="group" aria-label="Room" data-room={room}>
      <button type="button" aria-pressed={room === "agents"} title={`The agents${agents} (${keyOf("room")})`} onClick={() => onRoom("agents")}>
        <Terminal />
        <span className="visually-hidden">Agents</span>
      </button>
      <button type="button" aria-pressed={room === "code"} title={`The code${code} (${keyOf("room")})`} onClick={() => onRoom("code")}>
        <CodeXml />
        <span className="visually-hidden">Code</span>
      </button>
    </div>
  );
}
