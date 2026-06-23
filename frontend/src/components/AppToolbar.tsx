import { useState } from "react";
import {
  AppBar,
  Box,
  Button,
  Chip,
  CircularProgress,
  Divider,
  IconButton,
  InputAdornment,
  Snackbar,
  TextField,
  Toolbar,
  Tooltip,
  Typography,
} from "@mui/material";
import PlayArrowIcon from "@mui/icons-material/PlayArrow";
import StopIcon from "@mui/icons-material/Stop";
import DeleteSweepIcon from "@mui/icons-material/DeleteSweep";
import VerifiedUserIcon from "@mui/icons-material/VerifiedUser";
import FilterAltIcon from "@mui/icons-material/FilterAlt";
import LanIcon from "@mui/icons-material/Lan";
import SettingsIcon from "@mui/icons-material/Settings";
import { Logo } from "./Logo";
import type { StatusInfo } from "../types";
import {
  clearSessions,
  installCert,
  setSystemProxy,
  startCapture,
  stopCapture,
} from "../api/bindings";

interface AppToolbarProps {
  status: StatusInfo | null;
  filter: string;
  onFilterChange: (value: string) => void;
  onClear: () => void;
  port: number;
  onPortChange: (p: number) => void;
  onOpenSettings: () => void;
}

export function AppToolbar({
  status,
  filter,
  onFilterChange,
  onClear,
  port,
  onPortChange,
  onOpenSettings,
}: AppToolbarProps) {
  const [busy, setBusy] = useState(false);
  const [toast, setToast] = useState("");
  const running = status?.running ?? false;
  const proxyOn = status?.proxyEnabled ?? false;

  const run = async (fn: () => Promise<unknown>, ok?: string) => {
    setBusy(true);
    try {
      await fn();
      if (ok) setToast(ok);
    } catch (e) {
      setToast(String(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <AppBar position="static" color="default" elevation={0}>
      <Toolbar variant="dense" sx={{ gap: 1, minHeight: 48 }}>
        <Box sx={{ display: "flex", alignItems: "center", gap: 0.75, mr: 1 }}>
          <Logo size={20} />
          <Typography variant="subtitle2" sx={{ fontWeight: 700 }}>
            SunnyPro
          </Typography>
        </Box>

        {!running ? (
          <Button
            variant="contained"
            color="success"
            startIcon={busy ? <CircularProgress size={14} /> : <PlayArrowIcon />}
            disabled={busy}
            onClick={() => run(() => startCapture(port))}
          >
            启动
          </Button>
        ) : (
          <Button
            variant="contained"
            color="error"
            startIcon={busy ? <CircularProgress size={14} /> : <StopIcon />}
            disabled={busy}
            onClick={() => run(() => stopCapture())}
          >
            停止
          </Button>
        )}

        <TextField
          size="small"
          label="端口"
          type="number"
          value={port}
          onChange={(e) => onPortChange(parseInt(e.target.value, 10) || 0)}
          disabled={running}
          sx={{ width: 96 }}
        />

        <Tooltip title="将系统代理指向本工具(需在抓包启动后)">
          <span>
            <Button
              variant={proxyOn ? "contained" : "outlined"}
              color={proxyOn ? "primary" : "inherit"}
              startIcon={<LanIcon />}
              disabled={busy || !running}
              onClick={() => run(() => setSystemProxy(!proxyOn))}
            >
              系统代理 {proxyOn ? "开" : "关"}
            </Button>
          </span>
        </Tooltip>

        <Tooltip title="生成并安装本地根证书(需用户授权)">
          <span>
            <Button
              variant="outlined"
              color="inherit"
              startIcon={<VerifiedUserIcon />}
              disabled={busy || !running}
              onClick={() =>
                run(async () => {
                  const r = await installCert();
                  setToast(r || "证书已处理");
                })
              }
            >
              证书
            </Button>
          </span>
        </Tooltip>

        <Tooltip title="清空会话">
          <span>
            <IconButton
              size="small"
              onClick={() =>
                run(async () => {
                  await clearSessions();
                  onClear();
                })
              }
            >
              <DeleteSweepIcon fontSize="small" />
            </IconButton>
          </span>
        </Tooltip>

        <Tooltip title="设置">
          <IconButton size="small" onClick={onOpenSettings}>
            <SettingsIcon fontSize="small" />
          </IconButton>
        </Tooltip>

        <Divider orientation="vertical" flexItem sx={{ mx: 1 }} />

        <TextField
          size="small"
          placeholder="过滤: method:POST status:>=400 host:api type:json"
          value={filter}
          onChange={(e) => onFilterChange(e.target.value)}
          sx={{ flex: 1, minWidth: 220 }}
          InputProps={{
            startAdornment: (
              <InputAdornment position="start">
                <FilterAltIcon fontSize="small" />
              </InputAdornment>
            ),
          }}
        />

        <Box sx={{ display: "flex", gap: 0.5 }}>
          <Chip
            size="small"
            label={running ? "抓包中" : "已停止"}
            color={running ? "success" : "default"}
            variant={running ? "filled" : "outlined"}
          />
          <Chip
            size="small"
            label={`代理 ${proxyOn ? "开" : "关"}`}
            color={proxyOn ? "primary" : "default"}
            variant={proxyOn ? "filled" : "outlined"}
          />
        </Box>
      </Toolbar>
      <Snackbar
        open={!!toast}
        autoHideDuration={4000}
        onClose={() => setToast("")}
        message={toast}
        anchorOrigin={{ vertical: "bottom", horizontal: "center" }}
      />
    </AppBar>
  );
}
