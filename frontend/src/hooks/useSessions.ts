import { useCallback, useEffect, useRef, useState } from "react";
import type { Summary } from "../types";
import { onSessionsChanged } from "../api/bindings";

export interface SessionsState {
  rows: Summary[];
  clear: () => void;
}

/**
 * Maintains the in-memory session list, fed by coalesced `sessions:changed`
 * batches from Go. Updates are buffered and applied on a fixed cadence so a
 * burst of capture traffic never triggers a render storm (the list stays
 * smooth at high session counts; bodies are never held here — only summaries).
 */
export function useSessions(): SessionsState {
  const mapRef = useRef<Map<number, Summary>>(new Map());
  const pendingRef = useRef<Summary[]>([]);
  const dirtyRef = useRef(false);
  const [rows, setRows] = useState<Summary[]>([]);

  useEffect(() => {
    const unsub = onSessionsChanged((batch) => {
      if (batch.length === 0) return;
      pendingRef.current.push(...batch);
      dirtyRef.current = true;
    });
    const timer = window.setInterval(() => {
      if (!dirtyRef.current) return;
      dirtyRef.current = false;
      const pending = pendingRef.current;
      pendingRef.current = [];
      const map = mapRef.current;
      for (const s of pending) map.set(s.id, s);
      const arr = Array.from(map.values());
      arr.sort((a, b) => b.id - a.id); // newest first
      setRows(arr);
    }, 250);
    return () => {
      unsub();
      window.clearInterval(timer);
    };
  }, []);

  const clear = useCallback(() => {
    mapRef.current.clear();
    pendingRef.current = [];
    dirtyRef.current = false;
    setRows([]);
  }, []);

  return { rows, clear };
}
