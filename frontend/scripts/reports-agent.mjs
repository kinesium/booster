import { appendFileSync } from "node:fs";

export const acts = (prompt, id) => appendFileSync(`${process.env.HOME}/acts.log`, `${JSON.stringify({ kind: "prompt", session: process.env.BOOSTER_SESSION_ID, id, prompt })}\n`);
