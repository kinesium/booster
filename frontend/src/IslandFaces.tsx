import { Bot, type LucideIcon } from "lucide-react";
import { useContext, type ReactNode } from "react";
import type { Session } from "./core";
import { keepFocus } from "./input";
import type { Word } from "./islandNews";
import { islandQuestion } from "./islandQuestion";
import { keyOf } from "./keys";
import { tabTitle } from "./model";
import { signOf } from "./ReportCard";
import { endWords } from "./reports";
import { ShortId } from "./ShortId";
import { ProjectMark, ProjectMarks } from "./ProjectMark";

export interface CallerOf {
  project?: string;
  /** The sign for what has no Project's mark; an agent's when none is given. */
  plain?: LucideIcon;
}

/** Who or what it is about, as a phone shows who calls: the mark of a Project, large, or a sign. */
export function Caller({ project, plain: Plain = Bot, children }: CallerOf & { children?: ReactNode }) {
  const marked = useContext(ProjectMarks).has(project ?? "");
  return (
    <span className="caller">
      {marked ? <ProjectMark project={project} named /> : <Plain />}
      {children}
    </span>
  );
}

interface AskProps {
  session: Session;
  /** Whose it is, when its name does not say so: its Agent's name, or its Project's. */
  of?: string;
  home: string;
  /** How many more questions wait behind this one. */
  more: number;
  onGo(): void;
  onLater(): void;
}

/** An agent's question in the island, as a call: who asks, the question, and the way to it. A click takes the keys from nothing. */
export function AskFace({ session, of, home, more, onGo, onLater }: AskProps) {
  const { text, code } = islandQuestion(session, home);
  return (
    <section className="call" aria-label={`${tabTitle(session)} asks`} onMouseDown={keepFocus}>
      <Caller project={session.project} />
      <div className="says">
        <h2>
          <span className="name">{tabTitle(session)}</span>
          <ShortId of={session} />
          {of && <span className="of">{of}</span>}
          {more > 0 && <span className="more">{more === 1 ? "1 more asks" : `${more} more ask`}</span>}
          <kbd title="This key goes to it">{keyOf("nextWaiting")}</kbd>
        </h2>
        <p className="asked">{text}</p>
      </div>
      <div className="take">
        <button className="act" type="button" title="It still waits: the bead beside the island counts it" onClick={onLater}>
          Later
        </button>
        <button className="act first" type="button" onClick={onGo}>
          Go to it
        </button>
      </div>
      {code && <code title={code}>{code}</code>}
    </section>
  );
}

/** A word that passes through the island: whose work ended and how, with the sign of its report at its mark, and what came of it. */
export function DoneFace({ word }: { word: Word }) {
  const { session, text } = word;
  const Sign = signOf(word);
  return (
    <div className="told" onMouseDown={keepFocus}>
      <Caller project={session.project}>
        <span className="sign">
          <Sign />
        </span>
      </Caller>
      <p>
        <strong>
          <span className="name">{tabTitle(session)}</span>
          <ShortId of={session} /> {endWords(word)}
        </strong>
        <span className="came">{text}</span>
      </p>
    </div>
  );
}
