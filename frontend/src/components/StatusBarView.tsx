import { Box } from "@mui/material";
import type { StatusInfo } from "../types";
import { formatBytes } from "../format";

interface StatusBarViewProps {
  status: StatusInfo | null;
  total: number;
}

export function StatusBarView({ status, total }: StatusBarViewProps) {
  const running = status?.running ?? false;
  return (
    <Box
      sx={{
        display: "flex",
        alignItems: "center",
        gap: 2,
        px: 1.5,
        height: 24,
        flexShrink: 0,
        borderTop: 1,
        borderColor: "divider",
        bgcolor: "background.paper",
        fontSize: 11,
        color: "text.secondary",
      }}
    >
      <Box sx={{ color: running ? "success.main" : "text.disabled" }}>
        ● {running ? `监听 :${status?.port}` : "未抓包"}
      </Box>
      <span>系统代理 {status?.proxyEnabled ? "开" : "关"}</span>
      <span>会话 {total}</span>
      <span>子消息 {status?.stats.subMsgs ?? 0}</span>
      <span>缓存 {formatBytes(status?.stats.blobBytes ?? 0)}</span>
      <Box sx={{ flex: 1 }} />
      <span>SunnyPro · Windows x64</span>
    </Box>
  );
}
