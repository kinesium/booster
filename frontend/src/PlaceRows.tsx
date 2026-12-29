import { ChartGantt, History, MessagesSquare, SquareKanban } from "lucide-react";
import { keyOf } from "./keys";
import { plural } from "./overview";

/** A place of every Project, which has a row of its own. */
export type SharedPlace = "board" | "overview" | "conversations" | "past";

/** The first rows of the Agents and the Projects views, and where they lead. */
export interface PlaceRowsProps {
  /** The place on the screen; null for another one. */
  place: SharedPlace | null;
  /** How many cards wait for the Operator. */
  forYou: number;
  /** How many conversations wait for the Operator. */
  asks: number;
  onPlace(to: SharedPlace): void;
  /** There is a row for the list of all past sessions. */
  past?: boolean;
}

/** The rows of the places that are of every Project: the Board, with how many cards wait in For you, the Overview, Conversations, with how many of them ask something, and the past sessions where they are asked for. */
export function PlaceRows({ place, forYou, asks, onPlace, past }: PlaceRowsProps) {
  return (
    <ul className="rail">
      <li>
        <button className="row" type="button" data-nav aria-current={place === "board"} title={`The Board (${keyOf("board")})`} onClick={() => onPlace("board")}>
          <SquareKanban />
          <span className="name">Board</span>
          {forYou > 0 && (
            <span className="end" title={`${plural(forYou, "card waits", "cards wait")} for you`}>
              {forYou} for you
            </span>
          )}
        </button>
      </li>
      <li>
        <button className="row" type="button" data-nav aria-current={place === "overview"} title={`The Overview (${keyOf("overview")})`} onClick={() => onPlace("overview")}>
          <ChartGantt />
          <span className="name">Overview</span>
        </button>
      </li>
      <li>
        <button className="row" type="button" data-nav aria-current={place === "conversations"} title={`Conversations, for talk of no Project (${keyOf("conversations")} begins one)`} onClick={() => onPlace("conversations")}>
          <MessagesSquare />
          <span className="name">Conversations</span>
          {asks > 0 && <span className="end asks">{asks} {asks === 1 ? "asks" : "ask"}</span>}
        </button>
      </li>
      {past && (
        <li>
          <button className="row" type="button" data-nav aria-current={place === "past"} onClick={() => onPlace("past")}>
            <History />
            <span className="name">All past sessions</span>
          </button>
        </li>
      )}
    </ul>
  );
}
