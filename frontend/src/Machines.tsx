import { Laptop, type LucideIcon } from "lucide-react";
import type { Stop } from "./sync";

interface Props {
  /** The name of the other one. */
  there: string;
  stop: Stop;
  /** What stands where the light stops. */
  knot?: LucideIcon;
  /** The light is on its way now. */
  runs?: boolean;
}

/** This machine and another one, with the line between them. Its light goes from one to the other, and stops where something stops it. */
export function Machines({ there, stop, knot: Knot, runs }: Props) {
  return (
    <div className="two-machines" data-stop={stop} aria-hidden="true">
      <span className="machine here">
        <i>
          <Laptop />
        </i>
        <span className="name">this machine</span>
      </span>
      <span className="wire">
        {runs && <i className="spark" />}
        {Knot && (
          <i className="knot">
            <Knot />
          </i>
        )}
      </span>
      <span className="machine there">
        <i>
          <Laptop />
        </i>
        <span className="name">{there}</span>
      </span>
    </div>
  );
}
