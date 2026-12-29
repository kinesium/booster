export class FieldKeys {
  private begun: HTMLTextAreaElement | null = null;
  private last: HTMLTextAreaElement | null = null;

  begin(first: HTMLTextAreaElement | null): void {
    if (!first || first === this.begun) return;
    this.begun = first;
    first.focus();
    first.setSelectionRange(first.value.length, first.value.length);
  }

  went(to: HTMLTextAreaElement): void {
    this.last = to;
  }

  lastIn(sheet: HTMLElement | null): HTMLTextAreaElement | null {
    return this.last && sheet?.contains(this.last) ? this.last : null;
  }
}
