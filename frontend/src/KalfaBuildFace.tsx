import { keepFocus } from "./input";
import type { KalfaNewsWords } from "./kalfaBuilds";

export function KalfaBuildFace({ words: { title, why, fault, passes }, onLeave }: { words: KalfaNewsWords; onLeave(): void }) {
  return (
    <section className="update-face kalfa-face" aria-label="An update of kalfa" onMouseDown={keepFocus}>
      <div className="says">
        <div>
          <p className="asked">{title}</p>
          {fault && <p className="why not">{fault}</p>}
          {why.map((line) => (
            <p key={line} className="why">
              {line}
            </p>
          ))}
        </div>
        {!passes && (
          <div className="take">
            <button className="act" type="button" onClick={onLeave}>
              Close
            </button>
          </div>
        )}
      </div>
    </section>
  );
}
