/**
 * The code of a walk: a read-only editor in the code room's look, with the light on the
 * lines that the voice is at. The code is as it was at the merge, so it is no file's
 * model.
 */

import * as monaco from "monaco-editor";
import { excerpt, widthTo, wordIn, type CodePane, type Lit } from "../walk/codePane";
import type { WalkLines } from "../walk/walk";

const scheme = "booster-walk";
/** The least that lies beside a few lines under the picture: the pane's edge and what stays free of the stage. */
const aroundLines = 102;
/** How far a line without the light still counts as near it. */
const near = 7;

export class WalkCode implements CodePane {
  private readonly editor: monaco.editor.IStandaloneCodeEditor;
  private readonly marks: monaco.editor.IEditorDecorationsCollection;
  private model: monaco.editor.ITextModel | null = null;

  constructor(
    private readonly host: HTMLElement,
    private readonly kind: "file" | "lines",
  ) {
    this.editor = monaco.editor.create(host, {
      model: null,
      readOnly: true,
      domReadOnly: true,
      automaticLayout: true,
      minimap: { enabled: false },
      contextmenu: false,
      folding: false,
      glyphMargin: false,
      stickyScroll: { enabled: false },
      overviewRulerLanes: 0,
      renderLineHighlight: "none",
      occurrencesHighlight: "off",
      selectionHighlight: false,
      matchBrackets: "never",
      guides: { indentation: false },
      hover: { enabled: "off" },
      links: false,
      ...(kind === "file" ? { lineNumbersMinChars: 4 } : { lineNumbers: "off", lineDecorationsWidth: 0, scrollBeyondLastLine: false, padding: { top: 0, bottom: 0 }, scrollbar: { vertical: "hidden", horizontal: "hidden", handleMouseWheel: false } }),
    });
    this.marks = this.editor.createDecorationsCollection();
  }

  show(lines: WalkLines, text: string, own: boolean, quick: boolean): Lit | null {
    const whole = text.split("\n");
    const shown = this.kind === "file" ? { text, lines } : excerpt(lines, whole);
    this.take(lines.path, shown.text);
    if (this.kind === "lines") this.fit();
    return this.light(shown.lines, own, quick);
  }

  private take(path: string, text: string): void {
    const uri = monaco.Uri.from({ scheme, path: `/${this.kind}/${path}` });
    if (this.model?.uri.toString() === uri.toString()) {
      if (this.model.getValue() !== text) this.model.setValue(text);
      return;
    }
    const had = this.model;
    monaco.editor.getModel(uri)?.dispose();
    this.model = monaco.editor.createModel(text, undefined, uri);
    this.editor.setModel(this.model);
    had?.dispose();
  }

  private get charWidth(): number {
    return this.editor.getOption(monaco.editor.EditorOption.fontInfo).typicalHalfwidthCharacterWidth;
  }
  private get lineHeight(): number {
    return this.editor.getOption(monaco.editor.EditorOption.lineHeight);
  }

  private textOf(line: number): string {
    return line >= 1 && line <= this.model!.getLineCount() ? this.model!.getLineContent(line) : "";
  }
  private columns(line: number, column: number): number {
    return widthTo(this.textOf(line), column, this.model!.getOptions().tabSize);
  }

  /** The pane is as large as its few lines. */
  private fit(): void {
    const count = this.model!.getLineCount();
    const longest = Math.max(...Array.from({ length: count }, (_, i) => this.columns(i + 1, this.textOf(i + 1).length + 1)));
    const room = (this.host.closest(".walk")?.clientWidth ?? Infinity) - aroundLines;
    this.host.style.width = `${Math.min(room, Math.ceil((longest + 2) * this.charWidth))}px`;
    this.host.style.height = `${count * this.lineHeight}px`;
    this.editor.layout();
  }

  private light(lines: WalkLines, own: boolean, quick: boolean): Lit | null {
    const count = this.model!.getLineCount();
    const [from, to] = [Math.max(1, Math.min(lines.from, count)), Math.max(1, Math.min(lines.to, count))];
    const word = own ? wordIn(lines, this.model!.getLinesContent()) : null;
    const range = (a: number, b: number) => new monaco.Range(a, 1, b, this.model!.getLineMaxColumn(b));
    const marks: monaco.editor.IModelDeltaDecoration[] = [];
    const dim = (a: number, b: number, inlineClassName: string) => a <= b && marks.push({ range: range(a, b), options: { inlineClassName } });
    if (this.kind === "file") {
      dim(1, from - near - 1, "walk-far");
      dim(Math.max(1, from - near), from - 1, "walk-near");
      dim(to + 1, Math.min(count, to + near), "walk-near");
      dim(to + near + 1, count, "walk-far");
      if (own) marks.push({ range: range(from, to), options: { isWholeLine: true, className: "walk-lit", linesDecorationsClassName: "walk-edge" } });
      else dim(from, to, "walk-near");
    }
    if (word) marks.push({ range: new monaco.Range(word.line, word.column, word.line, word.column + word.length), options: { className: "walk-word" } });
    this.marks.set(marks);
    const last = word ? word.line : to;
    const end = this.columns(last, word ? word.column + word.length : this.textOf(last).trimEnd().length + 1) * this.charWidth;
    if (this.kind === "file") return this.scroll(from, to, word?.line ?? null, end, quick);
    this.editor.setScrollLeft(word ? Math.max(0, end + 2 * this.charWidth - this.editor.getLayoutInfo().contentWidth) : 0);
    return null;
  }

  private scroll(from: number, to: number, wordLine: number | null, end: number, quick: boolean): Lit {
    const { height, width, contentLeft } = this.editor.getLayoutInfo();
    const middle = (this.editor.getTopForLineNumber(from) + this.editor.getBottomForLineNumber(to)) / 2;
    const top = Math.min(Math.max(0, middle - height * 0.4), Math.max(0, this.editor.getScrollHeight() - height));
    const left = wordLine === null ? 0 : Math.max(0, contentLeft + end + 48 - width);
    this.editor.setScrollPosition({ scrollTop: top, scrollLeft: left }, quick ? monaco.editor.ScrollType.Immediate : monaco.editor.ScrollType.Smooth);
    const rows = (a: number, b: number) => ({ top: this.editor.getTopForLineNumber(a) - top, bottom: this.editor.getBottomForLineNumber(b) - top });
    return { x: contentLeft + end - left, ...rows(wordLine ?? from, wordLine ?? to), lines: rows(from, to) };
  }

  dispose(): void {
    this.marks.clear();
    this.editor.dispose();
    this.model?.dispose();
  }
}
