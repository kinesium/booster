import { readFileSync } from "node:fs";

const { subject, prompt = "" } = JSON.parse(readFileSync(0, "utf8"));
const other = prompt.match(/^Another thing, (.+?):/)?.[1];
const result = subject !== undefined && other ? `the talk / ${other}\n+ ${other}` : "=";
console.log(JSON.stringify({ type: "result", subtype: "success", result }));
