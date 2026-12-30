import { useEffect, useState, type RefObject } from "react";

/** Whether a place is at least so wide, in px. */
export function useIsWide(of: RefObject<HTMLElement>, least: number): boolean {
  const [is, setIs] = useState(true);
  useEffect(() => {
    const watch = new ResizeObserver(([entry]) => setIs(entry.borderBoxSize[0].inlineSize >= least));
    watch.observe(of.current!);
    return () => watch.disconnect();
  }, [of, least]);
  return is;
}
