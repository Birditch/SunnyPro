import { useMemo, useRef, useState } from "react";
import { Box, InputBase } from "@mui/material";
import { useVirtualizer } from "@tanstack/react-virtual";
import type { Summary } from "../types";
import type { ThemeMode } from "../theme";
import { formatBytes, formatClock, matchFilter, shortType } from "../format";
import { rowColor, type ColorRule } from "../colors";
import { MonoFont } from "../theme";

const COLS = "54px 78px 54px 46px 54px 150px minmax(110px,1fr) 52px 66px 104px 40px";
const HEADERS = ["#", "时间", "方式", "状态", "协议", "Host", "Path", "类型", "大小", "进程", "态"];
const ROW_H = 26;

interface ColFilters {
  method: string;
  status: string;
  host: string;
  path: string;
  type: string;
  process: string;
}
const EMPTY: ColFilters = { method: "", status: "", host: "", path: "", type: "", process: "" };

interface SessionTableProps {
  rows: Summary[];
  filter: string;
  selectedId: number | null;
  onSelect: (id: number) => void;
  colorRules: ColorRule[];
  mode: ThemeMode;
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
  colorRules,
  mode,
}: SessionTableProps) {
  const [col, setCol] = useState<ColFilters>(EMPTY);

  const filtered = useMemo(() => {
    const has = filter || Object.values(col).some(Boolean);
    if (!has) return rows;
    const ci = (v: string) => v.trim().toLowerCase();
    return rows.filter((r) => {
      if (filter && !matchFilter(r, filter)) return false;
      if (col.method && !(r.method || "").toLowerCase().includes(ci(col.method))) return false;
      if (col.status && !String(r.status || "").includes(ci(col.status))) return false;
      if (col.host && !(r.host || r.remoteAddr || "").toLowerCase().includes(ci(col.host))) return false;
      if (col.path && !(r.path || "").toLowerCase().includes(ci(col.path))) return false;
      if (col.type && !shortType(r.mimeType).includes(ci(col.type))) return false;
      if (col.process && !(r.processName || "").toLowerCase().includes(ci(col.process))) return false;
      return true;
    });
  }, [rows, filter, col]);

  const parentRef = useRef<HTMLDivElement>(null);
  const virt = useVirtualizer({
    count: filtered.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => ROW_H,
    overscan: 24,
  });

  const setF = (k: keyof ColFilters) => (e: React.ChangeEvent<HTMLInputElement>) =>
    setCol((c) => ({ ...c, [k]: e.target.value }));

  return (
    <Box sx={{ display: "flex", flexDirection: "column", height: "100%", minHeight: 0 }}>
      {/* header */}
      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: COLS,
          borderBottom: 1,
          borderColor: "divider",
          bgcolor: "background.paper",
          height: ROW_H,
          fontWeight: 700,
          color: "text.secondary",
          flexShrink: 0,
        }}
      >
        {HEADERS.map((h) => (
          <Box key={h} sx={{ ...cellSx, fontSize: 11 }}>
            {h}
          </Box>
        ))}
      </Box>
      {/* per-column filter row */}
      <Box
        sx={{
          display: "grid",
          gridTemplateColumns: COLS,
          borderBottom: 1,
          borderColor: "divider",
          bgcolor: "background.paper",
          height: 24,
          flexShrink: 0,
        }}
      >
        <Box />
        <Box />
        <FilterCell value={col.method} onChange={setF("method")} ph="方式" />
        <FilterCell value={col.status} onChange={setF("status")} ph="码" />
        <Box />
        <FilterCell value={col.host} onChange={setF("host")} ph="Host" />
        <FilterCell value={col.path} onChange={setF("path")} ph="Path" />
        <FilterCell value={col.type} onChange={setF("type")} ph="类型" />
        <Box />
        <FilterCell value={col.process} onChange={setF("process")} ph="进程" />
        <Box />
      </Box>
      {/* body */}
      <Box ref={parentRef} sx={{ flex: 1, overflow: "auto", minHeight: 0 }}>
        <Box sx={{ height: virt.getTotalSize(), position: "relative", width: "100%" }}>
          {virt.getVirtualItems().map((vi) => {
            const r = filtered[vi.index];
            if (!r) return null;
            const selected = r.id === selectedId;
            const color = rowColor(r, colorRules, mode);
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
                  color: color || "text.primary",
                  borderBottom: 1,
                  borderColor: "rgba(128,128,128,0.12)",
                  bgcolor: selected ? "action.selected" : "transparent",
                  "&:hover": { bgcolor: selected ? "action.selected" : "action.hover" },
                  opacity: r.state === "capturing" ? 0.65 : 1,
                }}
              >
                <Box sx={{ ...cellSx, fontFamily: MonoFont, opacity: 0.6 }}>{r.id}</Box>
                <Box sx={{ ...cellSx, fontFamily: MonoFont }}>{formatClock(r.time)}</Box>
                <Box sx={{ ...cellSx, fontWeight: 700 }}>{r.method || r.kind.toUpperCase()}</Box>
                <Box sx={{ ...cellSx, fontFamily: MonoFont }}>{r.status || (r.error ? "ERR" : "")}</Box>
                <Box sx={{ ...cellSx }}>{r.proto || r.kind}</Box>
                <Box sx={{ ...cellSx }}>{r.host || r.remoteAddr}</Box>
                <Box sx={{ ...cellSx }}>{r.path}</Box>
                <Box sx={{ ...cellSx }}>{shortType(r.mimeType)}</Box>
                <Box sx={{ ...cellSx, justifyContent: "flex-end", fontFamily: MonoFont }}>
                  {formatBytes(r.respSize || r.reqSize)}
                </Box>
                <Box sx={{ ...cellSx }}>{r.processName}</Box>
                <Box sx={{ ...cellSx, justifyContent: "center" }}>{stateGlyph(r.state, r.error)}</Box>
              </Box>
            );
          })}
        </Box>
      </Box>
    </Box>
  );
}

function FilterCell({
  value,
  onChange,
  ph,
}: {
  value: string;
  onChange: (e: React.ChangeEvent<HTMLInputElement>) => void;
  ph: string;
}) {
  return (
    <Box sx={{ px: 0.5, display: "flex", alignItems: "center" }}>
      <InputBase
        value={value}
        onChange={onChange}
        placeholder={ph}
        sx={{
          fontSize: 11,
          width: "100%",
          px: 0.5,
          borderRadius: 0.5,
          bgcolor: "action.hover",
          "& input": { p: 0, height: 18 },
        }}
      />
    </Box>
  );
}

function stateGlyph(state: string, error?: string) {
  if (error || state === "error") return <span style={{ color: "#EF5350" }}>✕</span>;
  if (state === "complete") return "✓";
  if (state === "tunneled") return <span style={{ color: "#FFA726" }}>T</span>;
  if (state === "capturing") return "…";
  return "";
}
