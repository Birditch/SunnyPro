import type { Summary } from "./types";

export function formatBytes(n: number): string {
  if (!n) return "0";
  const units = ["B", "KB", "MB", "GB"];
  let v = n;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i += 1;
  }
  return `${i === 0 ? v : v.toFixed(1)}${units[i]}`;
}

export function formatTime(ms: number): string {
  if (!ms) return "";
  const d = new Date(ms);
  const hh = String(d.getHours()).padStart(2, "0");
  const mm = String(d.getMinutes()).padStart(2, "0");
  const ss = String(d.getSeconds()).padStart(2, "0");
  const mmm = String(d.getMilliseconds()).padStart(3, "0");
  return `${hh}:${mm}:${ss}.${mmm}`;
}

/** Wall-clock time to the second (HH:MM:SS). */
export function formatClock(ms: number): string {
  if (!ms) return "";
  const d = new Date(ms);
  const hh = String(d.getHours()).padStart(2, "0");
  const mm = String(d.getMinutes()).padStart(2, "0");
  const ss = String(d.getSeconds()).padStart(2, "0");
  return `${hh}:${mm}:${ss}`;
}

export function formatDuration(ms: number): string {
  if (!ms) return "";
  if (ms < 1000) return `${ms}ms`;
  return `${(ms / 1000).toFixed(2)}s`;
}

export function statusColor(status?: number): string {
  if (!status) return "#9E9E9E";
  if (status < 200) return "#90CAF9";
  if (status < 300) return "#66BB6A";
  if (status < 400) return "#FFCA28";
  if (status < 500) return "#FF7043";
  return "#EF5350";
}

export function methodColor(method?: string): string {
  switch ((method || "").toUpperCase()) {
    case "GET":
      return "#66BB6A";
    case "POST":
      return "#FFCA28";
    case "PUT":
      return "#42A5F5";
    case "DELETE":
      return "#EF5350";
    case "PATCH":
      return "#AB47BC";
    default:
      return "#90A4AE";
  }
}

export function shortType(mime?: string): string {
  if (!mime) return "";
  const m = mime.toLowerCase();
  if (m.includes("json")) return "json";
  if (m.includes("html")) return "html";
  if (m.includes("javascript")) return "js";
  if (m.includes("css")) return "css";
  if (m.includes("image/")) return m.split("/")[1] || "img";
  if (m.includes("xml")) return "xml";
  if (m.includes("text/")) return "text";
  if (m.includes("font")) return "font";
  if (m.includes("octet-stream")) return "bin";
  return m.split("/").pop() || m;
}

/**
 * Minimal client-side filter DSL for the toolbar:
 *   method:POST status:>=400 host:api type:json process:chrome pid:123 <free text>
 */
export function matchFilter(s: Summary, query: string): boolean {
  const q = query.trim();
  if (!q) return true;
  const tokens = q.split(/\s+/);
  for (const tok of tokens) {
    const idx = tok.indexOf(":");
    if (idx > 0) {
      const key = tok.slice(0, idx).toLowerCase();
      const val = tok.slice(idx + 1).toLowerCase();
      if (!matchToken(s, key, val)) return false;
    } else {
      if (!(s.url || "").toLowerCase().includes(tok.toLowerCase())) return false;
    }
  }
  return true;
}

function matchToken(s: Summary, key: string, val: string): boolean {
  switch (key) {
    case "method":
      return (s.method || "").toLowerCase() === val;
    case "host":
      return (s.host || "").toLowerCase().includes(val);
    case "type":
      return shortType(s.mimeType).includes(val);
    case "process":
      return (s.processName || "").toLowerCase().includes(val);
    case "pid":
      return String(s.pid) === val;
    case "kind":
      return s.kind === val;
    case "status":
      return matchNumeric(s.status || 0, val);
    default:
      return (s.url || "").toLowerCase().includes(val);
  }
}

function matchNumeric(n: number, expr: string): boolean {
  const m = expr.match(/^(>=|<=|>|<|=)?(\d+)$/);
  if (!m) return false;
  const op = m[1] || "=";
  const target = parseInt(m[2], 10);
  switch (op) {
    case ">=":
      return n >= target;
    case "<=":
      return n <= target;
    case ">":
      return n > target;
    case "<":
      return n < target;
    default:
      return n === target;
  }
}
