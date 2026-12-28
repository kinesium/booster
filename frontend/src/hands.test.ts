import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { Hands, tellLongRest, whenTheyRest } from "./hands";

beforeEach(() => void vi.useFakeTimers());
afterEach(() => void vi.useRealTimers());

function follow(boxOpen = () => false, asked = () => false) {
  const hands = new Hands();
  const act = vi.fn();
  return { hands, act, end: whenTheyRest(hands, act, { boxOpen, asked }) };
}

test("the page changes once the hands rest, and asks again while nothing happens", () => {
  const { hands, act, end } = follow();
  vi.advanceTimersByTime(2500);
  hands.touch();
  vi.advanceTimersByTime(2500);
  expect(act).not.toHaveBeenCalled();
  vi.advanceTimersByTime(500);
  expect(act).toHaveBeenCalledTimes(1);
  vi.advanceTimersByTime(3000);
  expect(act).toHaveBeenCalledTimes(2);
  end();
  vi.advanceTimersByTime(10_000);
  expect(act).toHaveBeenCalledTimes(2);
});

test("text that is typed and not sent holds the page, until it is sent or its field is gone", () => {
  for (const change of [{ value: " " }, { isConnected: false }]) {
    const { hands, act, end } = follow();
    const field = { isConnected: true, value: "half a thought" };
    hands.typed(field);
    vi.advanceTimersByTime(600_000);
    expect(act).not.toHaveBeenCalled();
    Object.assign(field, change);
    vi.advanceTimersByTime(500);
    expect(act).toHaveBeenCalledTimes(1);
    end();
  }
});

test("an open box holds the page", () => {
  let open = true;
  const { act } = follow(() => open);
  vi.advanceTimersByTime(60_000);
  expect(act).not.toHaveBeenCalled();
  open = false;
  vi.advanceTimersByTime(500);
  expect(act).toHaveBeenCalledTimes(1);
});

test("what the Operator asked for waits once for no rest and no box, but for text that is not sent", () => {
  const { hands, act } = follow(() => true, () => true);
  const field = { isConnected: true, value: "half a thought" };
  hands.typed(field);
  vi.advanceTimersByTime(60_000);
  expect(act).not.toHaveBeenCalled();
  field.value = "";
  hands.touch();
  vi.advanceTimersByTime(500);
  expect(act).toHaveBeenCalledTimes(1);
  vi.advanceTimersByTime(60_000); // the page is still there, and so is the box
  expect(act).toHaveBeenCalledTimes(1);
});

test("a rest of five minutes is told once, and so is its end", () => {
  const hands = new Hands();
  const tell = vi.fn();
  let open = false;
  const end = tellLongRest(hands, tell, () => open);
  vi.advanceTimersByTime(4 * 60_000);
  hands.touch();
  vi.advanceTimersByTime(4 * 60_000);
  expect(tell).not.toHaveBeenCalled();
  vi.advanceTimersByTime(20 * 60_000);
  expect(tell.mock.calls).toEqual([[true]]);
  hands.touch();
  vi.advanceTimersByTime(5000);
  expect(tell.mock.calls).toEqual([[true], [false]]);
  open = true;
  vi.advanceTimersByTime(20 * 60_000);
  expect(tell).toHaveBeenCalledTimes(2);
  end();
});
