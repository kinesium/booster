import { Pause } from "lucide-react";
import { useState, type KeyboardEvent, type ReactNode } from "react";
import { askedText } from "./activity";
import { useNow } from "./clock";
import type { Card, Core, PauseState, Session } from "./core";
import { keepFocus } from "./input";
import { tabTitle } from "./model";
import { commandOf, commandText, pausedOf, runsOn, waitsForGoOn, workNow } from "./pauseWork";
import { KeyBox } from "./popup";
import { ProjectMark } from "./ProjectMark";
import { ShortId } from "./ShortId";
import { ageOf } from "./tree";
import { messageOf } from "./usePlan";

interface Props {
  core: Pick<Core, "pauseAll" | "pauseStarts" | "cutOff">;
  sessions: readonly Session[];
  cards: readonly Card[];
  home: string;
  pause?: PauseState;
  onDismiss(): void;
}

const clockOf = (iso: string) => (iso ? new Date(iso).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: false }) : "");

export function PauseDialog({ core, sessions, cards, home, pause, onDismiss }: Props) {
  const [failed, setFailed] = useState("");
  const [busy, setBusy] = useState(false);
  const [cut, setCut] = useState<readonly string[]>([]);
  const now = useNow(10_000);
  const run = (does: Promise<void>) => {
    setBusy(true);
    setFailed("");
    does.then(onDismiss, (e: unknown) => {
      setBusy(false);
      setFailed(messageOf(e));
    });
  };
  const cutOff = (id: string, command: string) => {
    setFailed("");
    setCut((all) => [...all, command]);
    core.cutOff(id).catch((e: unknown) => {
      setCut((all) => all.filter((c) => c !== command));
      setFailed(messageOf(e));
    });
  };
  const first = () => !busy && run(core.pauseAll(!pause));
  const enter = (ev: KeyboardEvent) => {
    if (ev.key !== "Enter") return;
    if (ev.target instanceof HTMLButtonElement) ev.target.click();
    else first();
  };
  const { thinks, runs, asks } = workNow(sessions);
  const paused = pause ? pausedOf(sessions, pause.stopped) : [];
  const goesOn = pause ? runsOn(sessions) : "";
  const waits = pause ? waitsForGoOn(sessions, cards) : "";
  const since = pause && clockOf(pause.since);

  const command = (s: Session) => {
    const tool = commandOf(s)!;
    const one = `${s.id} ${tool.since}`;
    return (
      <Row key={s.id} of={s} end={tool.since && ageOf(tool.since, now)}>
        <code title={commandText(s)}>{commandText(s)}</code>
        {pause && (
          <button className="act cut" type="button" disabled={cut.includes(one)} aria-label={`Cut off the command of ${tabTitle(s)} now`} onMouseDown={keepFocus} onClick={() => cutOff(s.id, one)}>
            Cut off now
          </button>
        )}
      </Row>
    );
  };

  return (
    <KeyBox label={pause ? "The pause of all work" : "Pause all work"} className="pause-face" onDismiss={onDismiss} onKeyDown={enter}>
      <header>
        <Pause aria-hidden="true" />
        <h2>{pause ? "Paused" : "Pause all work"}</h2>
        <span>{since ? `since ${since}, on this machine` : "on this machine"}</span>
      </header>
      <div className="pause-list">
        {!pause && <Names title="stop at once" one="stops at once" of={thinks} />}
        <Part title={pause ? "still end a command" : "first end the command that runs"} one={pause ? "still ends a command" : "first ends the command that runs"} of={runs}>
          <ul>{runs.map(command)}</ul>
        </Part>
        {pause && <Names title="are paused" one="is paused" of={paused} />}
        {goesOn && <p>{goesOn}</p>}
        <Part title={pause ? "ask you" : "ask you, and their questions stay open"} one={pause ? "asks you" : "asks you, and its question stays open"} of={asks}>
          <ul>
            {asks.map((s) => (
              <Row key={s.id} of={s}>
                <span className="says">{askedText(s, home)}</span>
              </Row>
            ))}
          </ul>
        </Part>
        {waits && (
          <section>
            <h3>Waits for Go on</h3>
            <p>{waits}</p>
          </section>
        )}
      </div>
      <p>{pause ? "Go on tells each agent that was stopped to go on, and cards start again." : "Until you say Go on, no card starts, and what programs send waits. What you type yourself still gets its answer."}</p>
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

function Part({ title, one, of, children }: { title: string; one: string; of: readonly Session[]; children: ReactNode }) {
  if (of.length === 0) return null;
  return (
    <section>
      <h3>
        {of.length} {of.length === 1 ? one : title}
      </h3>
      {children}
    </section>
  );
}

const Row = ({ of, end, children }: { of: Session; end?: string; children: ReactNode }) => (
  <li>
    <ProjectMark project={of.project} named />
    <b>{tabTitle(of)}</b>
    <ShortId of={of} />
    {children}
    {end && <span className="end">{end}</span>}
  </li>
);

const Names = ({ title, one, of }: { title: string; one: string; of: readonly Session[] }) => (
  <Part title={title} one={one} of={of}>
    <ul className="names">
      {of.map((s) => (
        <li key={s.id}>
          <ProjectMark project={s.project} named />
          {tabTitle(s)}
        </li>
      ))}
    </ul>
  </Part>
);
