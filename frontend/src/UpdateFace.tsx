import { Check } from "lucide-react";
import type { CSSProperties } from "react";
import { keepFocus } from "./input";
import { KeyBox } from "./popup";
import type { TwoVersions, UpdatedWord, UpdateWords } from "./update";

/** The threads between the two jellyfish, one from each arm: its colour (the lights in design/logo/jellyfish.mjs), its way, and where its light rests. */
const threads = [
  { colour: "#86c4ff", way: "M99 77 C180 112 330 112 420 77", at: 36 },
  { colour: "#ffa53d", way: "M104 88 C200 134 340 132 427 92", at: 58 },
  { colour: "#5fdcc4", way: "M116 80 C210 62 340 62 441 82", at: 80 },
];
/** Where the lights are while the version that runs keeps the sessions. */
const atHome = 5;

/** The version that runs and another one, each a jellyfish, and the sessions as lights on the threads between them. */
function Versions({ here, there, lit, runs }: TwoVersions) {
  return (
    <div className="two-versions" data-lit={lit} aria-hidden="true">
      <svg viewBox="0 0 568 122">
        {threads.map((t) => (
          <path key={t.way} d={t.way} stroke={t.colour} />
        ))}
      </svg>
      <i className="jelly here" />
      <i className="jelly there" />
      {threads.map((t) => (
        <i key={t.way} className={runs ? "session runs" : "session"} style={{ "--c": t.colour, "--at": `${lit === "here" ? atHome : t.at}%`, offsetPath: `path("${t.way}")` } as CSSProperties} />
      ))}
      <span className="number here">{here}</span>
      <span className="number there">{there}</span>
    </div>
  );
}

function PageLink({ page, onPage }: { page: string; onPage(url: string): void }) {
  return (
    <button type="button" className="page-link" title={page} onClick={() => onPage(page)}>
      What is new
    </button>
  );
}

interface Props {
  words: UpdateWords;
  /** The Operator opened it, so it has the keys; else it came by itself. */
  own: boolean;
  onClick(): void;
  onPage(url: string): void;
  onLeave(): void;
}

/** Another version of booster in the island: that it is here, that it takes over, or why it did not. In the Operator's own, Enter is the first button. */
export function UpdateFace({ words, own, onClick, onPage, onLeave }: Props) {
  const { title, why, fault, page, click, first, away } = words;
  const inside = (
    <>
      <Versions {...words} />
      <div className="says">
        <div>
          <p className="asked">{title}</p>
          {fault && <p className="why not">{fault}</p>}
          {why.map((line, i) => (
            <p key={line} className="why">
              {line} {page && i === why.length - 1 && <PageLink page={page} onPage={onPage} />}
            </p>
          ))}
          {page && why.length === 0 && (
            <p className="why">
              <PageLink page={page} onPage={onPage} />
            </p>
          )}
        </div>
        <div className="take" onMouseDown={keepFocus}>
          <button className="act" type="button" onClick={onLeave}>
            {away}
          </button>
          {click && (
            <button className="act first" type="button" onClick={onClick}>
              {first}
            </button>
          )}
        </div>
      </div>
    </>
  );
  return own ? (
    <KeyBox label="An update of booster" className="update-face" onDismiss={onLeave} onKeyDown={(ev) => ev.key === "Enter" && (click ? onClick() : onLeave())}>
      {inside}
    </KeyBox>
  ) : (
    <section className="update-face" aria-label="An update of booster" onMouseDown={keepFocus}>
      {inside}
    </section>
  );
}

/** The word that passes through the island once another version runs: the jellyfish with a tick. */
export function UpdatedFace({ word: { title, came, page }, onPage }: { word: UpdatedWord; onPage(url: string): void }) {
  return (
    <div className="told updated" onMouseDown={keepFocus}>
      <span className="caller">
        <i className="jelly" />
        <span className="sign">
          <Check />
        </span>
      </span>
      <p>
        <strong>{title}</strong>
        <span className="came">
          {came} {page && <PageLink page={page} onPage={onPage} />}
        </span>
      </p>
    </div>
  );
}
