import { useEffect, useState } from "react";
import type { StatusInfo } from "../types";
import { getStatus } from "../api/bindings";

/** Polls the combined engine/store status for the toolbar + status bar. */
export function useStatus(intervalMs = 1000): StatusInfo | null {
  const [status, setStatus] = useState<StatusInfo | null>(null);
  useEffect(() => {
    let alive = true;
    const poll = async () => {
      try {
        const s = await getStatus();
        if (alive) setStatus(s);
      } catch {
        /* backend not ready / not running under Wails */
      }
    };
    poll();
    const t = window.setInterval(poll, intervalMs);
    return () => {
      alive = false;
      window.clearInterval(t);
    };
  }, [intervalMs]);
  return status;
}
