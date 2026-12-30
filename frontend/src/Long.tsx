import { useState } from "react";

/** A text longer than this many characters shows its begin first. */
const longText = 420;

/** A text of a Task Record, as plain text; a long one opens on a click. */
export function Long({ text, dim = false, most = longText }: { text: string | undefined; dim?: boolean; most?: number }) {
  const [all, setAll] = useState(false);
  if (!text) return null;
  const cut = !all && text.length > most;
  return (
    <p className={dim ? "long dim" : "long"}>
      {cut ? `${text.slice(0, most).trimEnd()}… ` : text}
      {cut && (
        <button type="button" className="rest" onClick={() => setAll(true)}>
          Show the rest
        </button>
      )}
    </p>
  );
}
