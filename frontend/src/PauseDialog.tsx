import { Pause } from "lucide-react";
import { useState } from "react";
import type { Core, PauseState, Session } from "./core";
import { keepFocus } from "./input";
import { tabTitle } from "./model";
import { pausedOf, workNow } from "./pauseWork";
import { KeyBox } from "./popup";
import { messageOf } from "./usePlan";

interface Props {
  core: Pick<Core, "pauseAll" | "pauseStarts">;
  sessions: readonly Session[];
  pause?: PauseState;
  onDismiss(): void;
}

export function PauseDialog({ core, sessions, pause, onDismiss }: Props) {
  const [failed, setFailed] = useState("");
  const [busy, setBusy] = useState(false);
  const run = (does: Promise<void>) => {
    setBusy(true);
    setFailed("");
    does.then(onDismiss, (e: unknown) => {
      setBusy(false);
      setFailed(messageOf(e));
    });
  };
  const first = () => !busy && run(core.pauseAll(!pause));
  const { thinks, runs, asks } = workNow(sessions);
  return (
    <KeyBox label={pause ? "The pause of all work" : "Pause all work"} className="pause-face" onDismiss={onDismiss} onKeyDown={(ev) => ev.key === "Enter" && first()}>
      <header>
        <Pause aria-hidden="true" />
        <h2>{pause ? "Paused" : "Pause all work"}</h2>
        <span>on this machine</span>
      </header>
      {pause ? (
        <>
          <Names title="still end a command" one="still ends a command" of={runs} />
          <Names title="are paused" one="is paused" of={pausedOf(sessions, pause.stopped)} />
        </>
      ) : (
        <>
          <Names title="stop at once" one="stops at once" of={thinks} />
          <Names title="first end the command that runs" one="first ends the command that runs" of={runs} />
        </>
      )}
      <Names title="ask you, and their questions stay open" one="asks you, and its question stays open" of={asks} />
      <p>{pause ? "Go on tells each agent that was stopped to go on, and cards start again." : "Until you say Go on, no card starts. What you type yourself still gets its answer."}</p>
      <footer className="take" onMouseDown={keepFocus}>
        {failed ? (
          <span className="not" role="alert">
            {failed}
          </span>
        ) : (
          <span />
        )}
        {!pause && (
          <button tabIndex={-1} className="act" type="button" disabled={busy} onClick={() => run(core.pauseStarts(true))}>
            Only the starts of cards
          </button>
        )}
        <button tabIndex={-1} className="act first" type="button" disabled={busy} onClick={first}>
          {pause ? "Go on" : "Pause all"}
          <kbd>Enter</kbd>
        </button>
      </footer>
    </KeyBox>
  );
}

function Names({ title, one, of }: { title: string; one: string; of: Session[] }) {
  if (of.length === 0) return null;
  return (
    <section>
      <h3>
        {of.length} {of.length === 1 ? one : title}
      </h3>
      <ul>
        {of.map((s) => (
          <li key={s.id}>
            {tabTitle(s)}
            {s.tool && s.status?.state === "working" && <code>{s.tool.detail || s.tool.name}</code>}
          </li>
        ))}
      </ul>
    </section>
  );
}
