import { useEffect, useState } from "react";

/** Milliseconds since the run started, ticking once a second while running. */
export function useRunElapsed(
  startedAt: number | undefined,
  running: boolean,
  endedAt?: number,
): number | undefined {
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (!running) return;
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [running]);
  if (startedAt === undefined) return undefined;
  const end = running ? now : endedAt;
  if (end === undefined) return undefined;
  return Math.max(0, end - startedAt);
}
