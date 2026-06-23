import { Box, IconButton, Tooltip } from "@mui/material";
import LightModeIcon from "@mui/icons-material/LightMode";
import DarkModeIcon from "@mui/icons-material/DarkMode";
import type { StatusInfo } from "../types";
import type { ThemeMode } from "../theme";
import { formatBytes } from "../format";

interface StatusBarViewProps {
  status: StatusInfo | null;
  total: number;
  mode: ThemeMode;
  onToggleMode: () => void;
}

export function StatusBarView({ status, total, mode, onToggleMode }: StatusBarViewProps) {
  const running = status?.running ?? false;
  return (
    <Box
      sx={{
        display: "flex",
        alignItems: "center",
        gap: 2,
        px: 1.5,
        height: 26,
        flexShrink: 0,
        borderTop: 1,
        borderColor: "divider",
        bgcolor: "background.paper",
        fontSize: 11,
        color: "text.secondary",
      }}
    >
      <span>{status?.proxyEnabled ? "已设置系统代理" : "未设置系统代理"}</span>
      <Box sx={{ display: "flex", alignItems: "center", gap: 0.5, color: running ? "success.main" : "text.disabled" }}>
        ● {running ? "正在捕获" : "已停止"}
      </Box>
      <span>{running ? `启动成功:${status?.port}` : "未启动"}</span>
      <span>会话 {total}</span>
      <span>子消息 {status?.stats.subMsgs ?? 0}</span>
      <span>缓存 {formatBytes(status?.stats.blobBytes ?? 0)}</span>
      <Box sx={{ flex: 1 }} />
      <span>SunnyPro · Windows x64</span>
      <Tooltip title={mode === "dark" ? "切换到亮色" : "切换到暗色"}>
        <IconButton size="small" onClick={onToggleMode} sx={{ p: 0.25, fontSize: 14 }}>
          {mode === "dark" ? (
            <LightModeIcon fontSize="inherit" />
          ) : (
            <DarkModeIcon fontSize="inherit" />
          )}
        </IconButton>
      </Tooltip>
    </Box>
  );
}
