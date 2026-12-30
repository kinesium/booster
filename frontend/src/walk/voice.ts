import { store, stored } from "../stored";

const key = "booster.walk.voice";
const none = "off";

/** The voice that the Operator chose for the walks, else the best one of this machine; "" for none. */
export function chosenVoice(voices: readonly string[]): string {
  const kept = stored(key);
  if (kept === none) return "";
  return voices.includes(kept) ? kept : (voices[0] ?? "");
}

export function keepVoice(voice: string): void {
  store(key, voice || none);
}

export function nameOf(voice: string): string {
  return voice ? voice.replace(/^./, (c) => c.toUpperCase()) : "No voice";
}
