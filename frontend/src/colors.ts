import type { Summary } from "./types";
import type { ThemeMode } from "./theme";

/** A list-coloring rule with separate colours per theme (cf. 列表配色 table). */
export interface ColorRule {
  id: string;
  name: string;
  dark: string;
  light: string;
  desc: string;
}

export const defaultColorRules: ColorRule[] = [
  { id: "tcp", name: "TCP", dark: "#B388FF", light: "#7C4DFF", desc: "如果是 TCP 请求" },
  { id: "udp", name: "UDP", dark: "#B388FF", light: "#7C4DFF", desc: "如果是 UDP 请求" },
  { id: "ws", name: "Websocket", dark: "#EA80FC", light: "#D500F9", desc: "如果是 WS/WSS 请求" },
  { id: "css", name: "CSS", dark: "#FF80AB", light: "#FF4081", desc: "如果响应是 CSS 文件" },
  { id: "js", name: "JS", dark: "#69F0AE", light: "#00C853", desc: "如果响应是 js 文件" },
  { id: "img", name: "图片", dark: "#90A4AE", light: "#607D8B", desc: "如果响应是 图片 文件" },
  { id: "doc", name: "文档", dark: "#82B1FF", light: "#2962FF", desc: "如果响应是 文档类型" },
  { id: "s-1", name: "-1", dark: "#FF8A80", light: "#FF1744", desc: "响应状态码为 -1 (失败)" },
  { id: "s301", name: "301", dark: "#FFEB3B", light: "#C6A700", desc: "响应状态码为 301" },
  { id: "s302", name: "302", dark: "#FFEB3B", light: "#C6A700", desc: "响应状态码为 302" },
  { id: "s401", name: "401", dark: "#FF8A80", light: "#FF1744", desc: "响应状态码为 401" },
  { id: "s403", name: "403", dark: "#FF8A80", light: "#FF1744", desc: "响应状态码为 403" },
  { id: "s404", name: "404", dark: "#FF8A80", light: "#FF1744", desc: "响应状态码为 404" },
  { id: "s4xx", name: "4xx", dark: "#FF8A80", light: "#FF1744", desc: "其它 4xx 客户端错误" },
  { id: "s5xx", name: "5xx", dark: "#FF5252", light: "#D50000", desc: "5xx 服务器错误" },
];

const KEY = "sunnypro-colors";

export function loadColorRules(): ColorRule[] {
  try {
    const raw = localStorage.getItem(KEY);
    if (raw) {
      const saved = JSON.parse(raw) as ColorRule[];
      const map = new Map(saved.map((r) => [r.id, r]));
      // keep default order/desc; override colours by id
      return defaultColorRules.map((d) => ({ ...d, ...(map.get(d.id) ?? {}) }));
    }
  } catch {
    /* ignore */
  }
  return defaultColorRules.map((r) => ({ ...r }));
}

export function saveColorRules(rules: ColorRule[]): void {
  try {
    localStorage.setItem(KEY, JSON.stringify(rules));
  } catch {
    /* ignore */
  }
}

/** Resolve the row colour for a session given the rules + current theme. */
export function rowColor(
  s: Summary,
  rules: ColorRule[],
  mode: ThemeMode
): string | undefined {
  const get = (id: string): string | undefined => {
    const r = rules.find((x) => x.id === id);
    return r ? (mode === "dark" ? r.dark : r.light) : undefined;
  };
  if (s.kind === "tcp") return get("tcp");
  if (s.kind === "udp") return get("udp");
  if (s.kind === "ws") return get("ws");

  const st = s.status || (s.error ? -1 : 0);
  if (st === -1) return get("s-1");
  if (st === 301) return get("s301");
  if (st === 302) return get("s302");
  if (st === 401) return get("s401");
  if (st === 403) return get("s403");
  if (st === 404) return get("s404");
  if (st >= 500) return get("s5xx");
  if (st >= 400) return get("s4xx");

  const m = (s.mimeType || "").toLowerCase();
  if (m.includes("css")) return get("css");
  if (m.includes("javascript")) return get("js");
  if (m.includes("image/")) return get("img");
  if (m.includes("html") || m.includes("xml") || m.includes("json") || m.includes("text/"))
    return get("doc");
  return undefined;
}
