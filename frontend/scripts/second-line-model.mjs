import { appendFileSync, readFileSync } from "node:fs";

const { name, state, asks, does } = JSON.parse(readFileSync(0, "utf8"));
appendFileSync(`${process.env.HOME}/model-runs`, `${JSON.stringify({ name, state, asks, does })}\n`);
const now = { works: "draws the last two piers", waits: "a list of old tours?", idle: name === "The night colours" ? "waits for the checks" : "the arrivals fit a phone" }[state];
console.log(JSON.stringify({ type: "result", subtype: "success", result: JSON.stringify({ task: "Show the harbor to its guests", status: "The piers are drawn", now }) }));
