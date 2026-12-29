/**
 * The voice of a walk. One sound element says all the parts: WebKit lets an element
 * play on that a click has started, and not each new one.
 */

/** The sound of a part, with the ms at which each beat begins in it and at last its length. */
export interface PartSound {
  begins: readonly number[];
  url: string;
}

export class Teller {
  private readonly audio = new Audio();
  private sound: PartSound | null = null;
  private ended = false;

  /** lost is called when it cannot be heard, refused when the page may not play it without a click. */
  constructor(
    private readonly lost: () => void,
    private readonly refused: () => void,
  ) {
    this.audio.preload = "auto";
    this.audio.addEventListener("ended", () => (this.ended = true));
    this.audio.addEventListener("error", () => this.sound && this.lost());
  }

  /** Where the voice is in this sound, in ms; null when it says another one or has said it all. */
  at(sound: PartSound): number | null {
    return this.sound === sound && !this.ended ? this.audio.currentTime * 1000 : null;
  }

  set rate(rate: number) {
    this.audio.defaultPlaybackRate = rate;
    this.audio.playbackRate = rate;
  }

  say(sound: PartSound, from: number): void {
    this.ended = false;
    const seek = () => (this.audio.currentTime = from / 1000);
    if (this.sound === sound && this.audio.readyState > 0) {
      seek();
    } else {
      this.sound = sound;
      this.audio.src = sound.url;
      // WebKit forgets a time that is set before it knows the sound.
      this.audio.addEventListener("loadedmetadata", () => this.sound === sound && seek(), { once: true });
    }
    this.goOn();
  }

  goOn(): void {
    this.audio.play().catch((e: unknown) => {
      if (e instanceof DOMException && e.name === "AbortError") return; // it was stopped before it began
      if (e instanceof DOMException && e.name === "NotAllowedError") this.refused();
      else this.lost();
    });
  }

  pause(): void {
    this.audio.pause();
  }

  stop(): void {
    this.sound = null;
    this.audio.pause();
  }

  dispose(): void {
    this.stop();
    this.audio.removeAttribute("src");
    this.audio.load();
  }
}
