import type { Session } from "./core";

/** What kalfa calls the work of a session by, as m3e3: beside its name, and whole where the name is cut. Nothing for a session without one. */
export const ShortId = ({ of }: { of?: Pick<Session, "shortId"> }) => (of?.shortId ? <span className="short-id">{of.shortId}</span> : null);
