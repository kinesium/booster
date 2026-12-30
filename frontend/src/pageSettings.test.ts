import { expect, test } from "vitest";
import { pageSettings, settingDefs, settingsFor } from "./pageSettings";

test("the page's settings are the schema's defaults until the settings name them", () => {
  expect(pageSettings({})).toEqual({
    theme: "deep-water",
    through: 0.5,
    blur: 45,
    refraction: 50,
    sessionKind: "claude",
    writtenOrder: false,
    autosave: true,
    serverIdle: 10 * 60_000,
    terminalFontSize: 14,
    scrollback: 10_000,
  });
  expect(pageSettings({ theme: "mine", "window.transparency": 80, "window.blur": 20, "window.refraction": 0, "sessions.kind": "pi", "files.writtenOrder": true, "editor.autosave": false, "languageServers.idleMinutes": 2, "terminal.fontSize": 16, "terminal.scrollback": 5000 })).toEqual({
    theme: "mine",
    through: 0.8,
    blur: 20,
    refraction: 0,
    sessionKind: "pi",
    writtenOrder: true,
    autosave: false,
    serverIdle: 2 * 60_000,
    terminalFontSize: 16,
    scrollback: 5000,
  });
});

test("a shell for New session, from an older file, means Claude Code", () => {
  expect(pageSettings({ "sessions.kind": "shell" }).sessionKind).toBe("claude");
});

test("a window has only the settings that its glass can follow", () => {
  expect(settingsFor({ glass: true, water: true })).toEqual(settingDefs);
  const gone = (look: Parameters<typeof settingsFor>[0]) => settingDefs.filter((d) => !settingsFor(look).includes(d)).map((d) => d.key);
  expect(gone({ glass: false })).toEqual(["window.transparency", "window.blur", "window.refraction"]);
  expect(gone({ glass: true })).toEqual(["window.blur", "window.refraction"]);
});

test("a value of the wrong type gives the default", () => {
  expect(pageSettings({ "terminal.fontSize": "big", "sessions.kind": "bash" })).toMatchObject({ terminalFontSize: 14, sessionKind: "claude" });
});
