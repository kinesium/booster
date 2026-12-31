import { Check, Copy } from "lucide-react";
import { useEffect, useState } from "react";

export const primary = (is: boolean) => (is ? "btn primary" : "btn");

const copiedFor = 2_000;

/** Copies a text, and says for a moment what came of it: of that text alone, so a button for another one says nothing. */
export function useCopy(onCopy: (text: string) => Promise<void>): { copy(text: string): void; saysOf(text: string): string } {
  const [said, setSaid] = useState<{ of: string; says: string } | null>(null);
  useEffect(() => {
    if (!said) return;
    const timer = setTimeout(() => setSaid(null), copiedFor);
    return () => clearTimeout(timer);
  }, [said]);
  return {
    copy: (text) =>
      void onCopy(text).then(
        () => setSaid({ of: text, says: "Copied" }),
        () => setSaid({ of: text, says: "Not copied" }),
      ),
    saysOf: (text) => (said?.of === text ? said.says : ""),
  };
}

export function CommandLine({ label, command, first = false, onCopy }: { label: string; command: string; first?: boolean; onCopy(text: string): Promise<void> }) {
  const { copy, saysOf } = useCopy(onCopy);
  const says = saysOf(command);
  return (
    <div className="setup-command">
      <code>{command}</code>
      <button
        type="button"
        className={`${primary(first)} sm`}
        aria-label={label}
        onClick={() => copy(command)}
      >
        {says === "Copied" ? <Check /> : <Copy />}
        <span role="status">{says || "Copy"}</span>
      </button>
    </div>
  );
}
