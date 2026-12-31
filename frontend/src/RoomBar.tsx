import { ArrowLeft, Folder, GitBranch, GitCompare, Hourglass, MessageCircleQuestionMark, PanelRightOpen, Plus, Split } from "lucide-react";
import type { ReactNode } from "react";
import type { Session } from "./core";
import type { Crew } from "./crew";
import { keepFocus } from "./input";
import { keyOf } from "./keys";
import { kindNames, questionIn, shortDir, statusText } from "./model";
import { SessionNameField } from "./NameField";
import { heldOf } from "./waiting";

interface Props {
  crew: Crew;
  /** The session on the screen. */
  session: Session;
  /** The reports of the session, where no column shows them. */
  plate: ReactNode;
  /** Begins one more thread beside the only one; none where the row of tabs has the button, and for another session. */
  onThread?(): void;
  /** Begins the thread that is offered for the last words, or leaves them here. */
  onOffer(take: boolean): void;
  /** Opens the column beside the session; none where it is open, and where it has no place. */
  onColumn?(): void;
  home: string;
  /** Its name is a field here, since it has no row on the screen. */
  renaming: boolean;
  /** The rename ends: the new name, or null to keep the old one. */
  onRenamed(name: string | null): void;
  /** Goes back to the Agent's main session. */
  onMain(): void;
  /** Types the first prompt that waits in the session now. */
  onDeliver(): void;
  /** What the agent's last text asks needs no answer. */
  onNoAnswer(): void;
  /** The changes of the checkout on the screen, when it has any. */
  changes: { files: number; added: number; removed: number } | null;
  /** Opens their review in the code room. */
  onReview(): void;
}

/**
 * The bar over the terminal: where the session on the screen runs, since the
 * island has its name, and the way back to the Agent's main one. At its end,
 * the offer of a new thread, what its agent asks in its last text, the prompts that wait in it and why, the
 * changes of the checkout on the screen, which open their review, and the plate
 * of its reports.
 */
export function RoomBar({ crew, session, plate, onThread, onOffer, onColumn, home, renaming, onRenamed, onMain, onDeliver, onNoAnswer, changes, onReview }: Props) {
  const { agent, main } = crew;
  const held = heldOf(session);
  const asks = questionIn(session);
  return (
    <div className="session-bar" onMouseDown={keepFocus} title={[kindNames[session.kind], session.dir, statusText(session)].filter(Boolean).join("\n")}>
      {main && main.id !== session.id && (
        <button className="btn sm back" type="button" title={`Back to ${agent!.name}'s main session (${keyOf("tab1")})`} onClick={onMain}>
          <ArrowLeft />
          main
          <kbd>{keyOf("tab1")}</kbd>
        </button>
      )}
      {renaming ? (
        <SessionNameField key={session.id} session={session} onEnd={onRenamed} />
      ) : (
        <>
          <span className="branch">
            {session.branch ? <GitBranch /> : <Folder />}
            <span>{session.branch || shortDir(session.dir, home)}</span>
          </span>
          {session.branch && <span className="dir">{shortDir(session.dir, home)}</span>}
        </>
      )}
      <span className="fill" />
      {session.proposes && (
        <span className="held-prompt offer" role="status" title={`Your last words open another subject: ${session.proposes.name}`}>
          <Split />
          <span>Another subject: {session.proposes.name}</span>
          <button className="btn sm" type="button" title="Begin a new thread with your last words; this one stops its work on them" onClick={() => onOffer(true)}>
            New thread
          </button>
          <button className="btn sm" type="button" title="Go on with it in this thread; so does your next prompt" onClick={() => onOffer(false)}>
            Stay here
          </button>
        </span>
      )}
      {asks && (
        <span className="held-prompt yours asks" role="status" title={asks}>
          <MessageCircleQuestionMark />
          <span>{asks}</span>
          <button className="btn sm" type="button" title="Take its mark off; an answer does so too" onClick={onNoAnswer}>
            Needs no answer
          </button>
        </span>
      )}
      {held && (
        <span className={held.yours ? "held-prompt yours" : "held-prompt"} role="status" title={`${held.text}\n${held.first}`}>
          <Hourglass />
          <span>{held.text}</span>
          {held.deliverable && (
            <button className="btn sm" type="button" title={`Deliver it now (${keyOf("deliver")}); your unsent text stays in the input\n${held.first}`} onClick={onDeliver}>
              Deliver now
            </button>
          )}
        </span>
      )}
      {changes && changes.files > 0 && (
        <button className="btn sm handoff" type="button" title="Review the changes in the code room" onClick={onReview}>
          <GitCompare />
          {changes.files === 1 ? "1 file" : `${changes.files} files`}
          {changes.added > 0 && <span className="add">+{changes.added}</span>}
          {changes.removed > 0 && <span className="del">-{changes.removed}</span>}
        </button>
      )}
      {onThread && !session.proposes && (
        <button className="btn sm thread" type="button" title={`New thread: another subject beside this one (${keyOf("new")})`} onClick={onThread}>
          <Plus />
          New thread
        </button>
      )}
      {plate}
      {onColumn && (
        <button className="fold" type="button" title="Show what runs for this thread and its reports" aria-label="Show what runs for this thread and its reports" onClick={onColumn}>
          <PanelRightOpen />
        </button>
      )}
    </div>
  );
}
