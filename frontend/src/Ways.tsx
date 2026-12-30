import { MessagesSquare, Network } from "lucide-react";
import { keyOf } from "./keys";
import { titled } from "./views";

export function Ways({ onDesk, onWay }: { onDesk: boolean; onWay(desk: boolean): void }) {
  const tipOf = (desk: boolean, title: string) => (desk === onDesk ? title : titled(title, keyOf("desk")));
  return (
    <div className="ways" role="group" aria-label="The two ways of work">
      <button type="button" aria-pressed={!onDesk} title={tipOf(false, "The Agents, which work by themselves")} onClick={() => onWay(false)}>
        <Network />
        <span className="name">Agents</span>
      </button>
      <button type="button" aria-pressed={onDesk} title={tipOf(true, "The Desk, where an agent does what you type")} onClick={() => onWay(true)}>
        <MessagesSquare />
        <span className="name">Desk</span>
      </button>
    </div>
  );
}
