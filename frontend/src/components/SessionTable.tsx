import { useMemo, useRef } from "react";
import { Box } from "@mui/material";
import { useVirtualizer } from "@tanstack/react-virtual";
import type { Summary } from "../types";
import {
  formatBytes,
  formatTime,
  matchFilter,
  methodColor,
  shortType,
  statusColor,
} from "../format";
import { MonoFont } from "../theme";

const COLS = "60px 92px 56px 48px 60px 170px minmax(120px,1fr) 56px 70px 120px 72px";
const HEADERS = [
  "#",
  "时间",
  "方法",
  "状态",
  "协议",
  "Host",
  "Path",
  "类型",
  "大小",
  "进程",
  "状态",
];
const ROW_H = 26;

interface SessionTableProps {
  rows: Summary[];
  filter: string;
  selectedId: number | null;
  onSelect: (id: number) => void;
}

const cellSx = {
  px: 1,
  overflow: "hidden",
  textOverflow: "ellipsis",
  whiteSpace: "nowrap" as const,
  display: "flex",
  alignItems: "center",
  fontSize: 12,
};

export function SessionTable({
  rows,
  filter,
  selectedId,
  onSelect,
}: SessionTableProps) {
  const filtered = useMemo(
    () => (filter ? rows.filter((r) => matchFilter(r, filter)) : rows),
    [rows, filter]
  );
  const parentRef = useRef<HTMLDivElement>(null);
  const virt = useVirtualizer({
    count: filtered.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => ROW_H,
    overscan: 24,
  });

  return (
    <Box
      sx={{ display: "flex", flexDirection: "column", height: "100%", minHeight: 0 }}
    >
      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: COLS,
          borderBottom: 1,
          borderColor: "divider",
          bgcolor: "background.paper",
          position: "sticky",
          top: 0,
          zIndex: 1,
          height: ROW_H,
          fontWeight: 700,
          color: "text.secondary",
        }}
      >
        {HEADERS.map((h) => (
          <Box key={h} sx={{ ...cellSx, fontSize: 11 }}>
            {h}
          </Box>
        ))}
      </Box>

      <Box ref={parentRef} sx={{ flex: 1, overflow: "auto", minHeight: 0 }}>
        <Box sx={{ height: virt.getTotalSize(), position: "relative", width: "100%" }}>
          {virt.getVirtualItems().map((vi) => {
            const r = filtered[vi.index];
            if (!r) return null;
            const selected = r.id === selectedId;
            return (
              <Box
                key={r.id}
                onClick={() => onSelect(r.id)}
                sx={{
                  position: "absolute",
                  top: 0,
                  left: 0,
                  width: "100%",
                  height: ROW_H,
                  transform: `translateY(${vi.start}px)`,
                  display: "grid",
                  gridTemplateColumns: COLS,
                  alignItems: "center",
                  cursor: "pointer",
                  borderBottom: 1,
                  borderColor: "rgba(255,255,255,0.04)",
                  bgcolor: selected ? "action.selected" : "transparent",
                  "&:hover": { bgcolor: selected ? "action.selected" : "action.hover" },
                  opacity: r.state === "capturing" ? 0.7 : 1,
                }}
              >
                <Box sx={{ ...cellSx, color: "text.disabled", fontFamily: MonoFont }}>
                  {r.id}
                </Box>
                <Box sx={{ ...cellSx, fontFamily: MonoFont, color: "text.secondary" }}>
                  {formatTime(r.time)}
                </Box>
                <Box sx={{ ...cellSx, color: methodColor(r.method), fontWeight: 700 }}>
                  {r.method || r.kind.toUpperCase()}
                </Box>
                <Box sx={{ ...cellSx, color: statusColor(r.status), fontFamily: MonoFont }}>
                  {r.status || (r.error ? "ERR" : "")}
                </Box>
                <Box sx={{ ...cellSx, color: "text.secondary" }}>{r.proto || r.kind}</Box>
                <Box sx={{ ...cellSx }}>{r.host || r.remoteAddr}</Box>
                <Box sx={{ ...cellSx, color: "text.secondary" }}>{r.path}</Box>
                <Box sx={{ ...cellSx, color: "text.secondary" }}>{shortType(r.mimeType)}</Box>
                <Box sx={{ ...cellSx, justifyContent: "flex-end", fontFamily: MonoFont }}>
                  {formatBytes(r.respSize || r.reqSize)}
                </Box>
                <Box sx={{ ...cellSx, color: "text.secondary" }}>{r.processName}</Box>
                <Box sx={{ ...cellSx }}>
                  <StateBadge state={r.state} error={r.error} />
                </Box>
              </Box>
            );
          })}
        </Box>
      </Box>
    </Box>
  );
}

function StateBadge({ state, error }: { state: string; error?: string }) {
  const color =
    error || state === "error"
      ? "#EF5350"
      : state === "complete"
      ? "#66BB6A"
      : state === "tunneled"
      ? "#FFA726"
      : "#90A4AE";
  const label =
    state === "capturing"
      ? "…"
      : state === "complete"
      ? "✓"
      : state === "error"
      ? "✕"
      : state === "tunneled"
      ? "T"
      : state;
  return <span style={{ color, fontWeight: 700 }}>{label}</span>;
}
