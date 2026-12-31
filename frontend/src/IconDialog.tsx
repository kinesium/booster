import { Bot } from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";
import { Fault } from "./AgentDialogs";
import { Becomes, WayInput } from "./Becomes";
import type { Core, IconLook, ProjectIcon } from "./core";
import { KeyBox } from "./popup";
import { MarkOf } from "./ProjectMark";
import { messageOf } from "./usePlan";

interface Props {
  core: Pick<Core, "projectIcon" | "drawIcon" | "showIcon">;
  project: string;
  onDismiss(): void;
}

const lookAgain = 1000;
const mostWords = 300;

export function saysOf(icon: ProjectIcon | null): string {
  if (!icon) return "";
  if (icon.state === "drawing") return "An agent looks at the repository and draws. It takes about half a minute, and goes on when you close this.";
  if (!icon.established) return `A new Project keeps its letters. An icon comes with 20 commits on 5 days; this one has ${counted(icon.commits, "commit")} on ${counted(icon.days, "day")}.`;
  if (icon.icon && !icon.letters) return `It shows ${icon.icon.shows}. An agent drew it from what the repository says.`;
  if (icon.icon) return `It has its letters. The icon that it keeps shows ${icon.icon.shows}.`;
  return "It has its letters. An agent can draw what the Project is, from what the repository says.";
}

const counted = (n: number, of: string) => `${n} ${of}${n === 1 ? "" : "s"}`;

export function IconDialog({ core, project, onDismiss }: Props) {
  const [icon, setIcon] = useState<ProjectIcon | null>(null);
  const [words, setWords] = useState("");
  const [failed, setFailed] = useState("");
  const [busy, setBusy] = useState(false);
  const field = useRef<HTMLInputElement>(null);
  const read = useCallback(() => core.projectIcon(project).then(setIcon, (e: unknown) => setFailed(messageOf(e))), [core, project]);
  const drawing = icon?.state === "drawing";

  useEffect(() => void read(), [read]);
  useEffect(() => {
    if (!drawing) return;
    const timer = setInterval(() => void read(), lookAgain);
    return () => clearInterval(timer);
  }, [drawing, read]);

  const act = (what: Promise<unknown>) => {
    setBusy(true);
    setFailed("");
    what
      .then(read, (e: unknown) => setFailed(messageOf(e)))
      .finally(() => setBusy(false));
  };
  const rests = !!icon && !drawing && !busy;
  useEffect(() => {
    const held = document.activeElement;
    if (held === document.body || held?.matches(":disabled")) field.current?.focus({ preventScroll: true });
  }, [rests]);
  const draw = () => rests && icon.established && act(core.drawIcon(project, words.trim()));
  const show = (look: IconLook) => rests && act(core.showIcon(project, look));
  const fault = failed || (icon?.state === "failed" ? `No icon came: ${icon.error}` : "");

  return (
    <KeyBox label={`The icon of ${project}`} className="becomes-face" onDismiss={onDismiss} onKeyDown={(ev) => ev.key === "Enter" && !ev.repeat && ev.target instanceof HTMLInputElement && draw()}>
      <Becomes
        mark={<MarkOf name={project} plain={Bot} />}
        title={`The icon of ${project}`}
        field={<WayInput ref={field} aria-label="What it should show" value={words} readOnly={!rests || !icon.established} maxLength={mostWords} placeholder={icon?.established ? "What should it show?" : project} onChange={(ev) => setWords(ev.target.value)} />}
      >
        <p className="says">{icon?.established ? "In your words, or empty for what the agent finds" : "Two letters on a colour"}</p>
      </Becomes>
      <div className="words">
        <div role="status" aria-busy={drawing || busy || !icon}>
          <p>{saysOf(icon)}</p>
          {fault && <Fault>{fault}</Fault>}
        </div>
      </div>
      <footer className="take">
        <span />
        {icon?.before && (
          <button type="button" className="act" disabled={!rests} title={`It shows ${icon.before.shows}`} onClick={() => show("before")}>
            The one before
          </button>
        )}
        {icon?.icon && (
          <button type="button" className="act" disabled={!rests} onClick={() => show(icon.letters ? "icon" : "letters")}>
            {icon.letters ? "Show the icon" : "Back to the letters"}
          </button>
        )}
        <button type="button" className="act first" disabled={!rests || !icon.established} onClick={draw}>
          {drawing ? `Draws, ${icon.seconds ?? 0} s` : icon?.icon ? "Draw another one" : "Draw an icon"}
          <kbd>Enter</kbd>
        </button>
      </footer>
    </KeyBox>
  );
}
