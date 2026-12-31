import { Hand, Navigation } from "lucide-react";
import { createContext, useContext, useState } from "react";
import type { ProjectMode } from "./autonomous";
import { keepFocus } from "./input";
import { listed } from "./overview";

export interface Modes {
  of(project: string): ProjectMode;
  opensWith(project: string): string[];
  open(project: string): Promise<void>;
}

export const ProjectModes = createContext<Modes>({ of: () => "none", opensWith: () => [], open: async () => {} });

export function ModeSwitch({ autonomous, closed, onSwitch }: { autonomous: boolean; closed: boolean; onSwitch(autonomous: boolean): void }) {
  return (
    <div className="ways" role="group" aria-label="Who starts it">
      <button type="button" aria-pressed={!autonomous} onMouseDown={keepFocus} onClick={() => onSwitch(false)}>
        <Hand />
        Guided
      </button>
      <button type="button" className="is-self" aria-pressed={autonomous} disabled={closed} onMouseDown={keepFocus} onClick={() => onSwitch(true)}>
        <Navigation />
        Autonomous
      </button>
    </div>
  );
}

export function WhyClosed({ project }: { project: string }) {
  const mode = useContext(ProjectModes).of(project);
  if (mode === "closed") return <ClosedProject key={project} project={project} />;
  return <>{project} has no Agent, so its cards stay guided.</>;
}

function ClosedProject({ project }: { project: string }) {
  const modes = useContext(ProjectModes);
  const [step, setStep] = useState<"closed" | "asks" | "opens">("closed");
  const [failed, setFailed] = useState("");
  const open = () => {
    setStep("opens");
    modes.open(project).catch((e: unknown) => {
      setFailed(e instanceof Error ? e.message : String(e));
      setStep("closed");
    });
  };
  if (step === "opens") return <>Opening {project}…</>;
  if (step === "asks")
    return (
      <>
        Open {listed(modes.opensWith(project))}? A card that you mark there then starts by itself, on all your machines. <Link onClick={open}>Yes, open it</Link> <Link onClick={() => setStep("closed")}>Leave it closed</Link>
      </>
    );
  return (
    <>
      {failed ? `${project} stays closed: ${failed}` : `${project} is closed for autonomous cards.`} <Link onClick={() => setStep("asks")}>Open {project}</Link>
    </>
  );
}

const Link = ({ onClick, children }: { onClick(): void; children: React.ReactNode }) => (
  <button className="board-link" type="button" onMouseDown={keepFocus} onClick={onClick}>
    {children}
  </button>
);
