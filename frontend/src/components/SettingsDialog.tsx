import { useEffect, useState } from "react";
import {
  Box,
  Button,
  Checkbox,
  Chip,
  Dialog,
  Divider,
  FormControlLabel,
  IconButton,
  List,
  ListItemButton,
  MenuItem,
  Select,
  Snackbar,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import CloseIcon from "@mui/icons-material/Close";
import TuneIcon from "@mui/icons-material/Tune";
import VerifiedUserIcon from "@mui/icons-material/VerifiedUser";
import MemoryIcon from "@mui/icons-material/Memory";
import PaletteIcon from "@mui/icons-material/Palette";
import AddIcon from "@mui/icons-material/Add";
import DeleteOutlineIcon from "@mui/icons-material/DeleteOutline";
import RestartAltIcon from "@mui/icons-material/RestartAlt";
import {
  applyOptions,
  closeDriver,
  exportCertToFile,
  importRootP12,
  installCert,
  openDriver,
  processAddName,
  processDelName,
  setCaptureAllProcess,
} from "../api/bindings";
import { defaultEngineOptions, type EngineOptions, type StatusInfo } from "../types";
import { defaultColorRules, saveColorRules, type ColorRule } from "../colors";

type Section = "general" | "cert" | "process" | "colors";
const NAV: { id: Section; label: string; icon: JSX.Element }[] = [
  { id: "general", label: "常规设置", icon: <TuneIcon fontSize="small" /> },
  { id: "cert", label: "SSL 证书", icon: <VerifiedUserIcon fontSize="small" /> },
  { id: "process", label: "进程拦截", icon: <MemoryIcon fontSize="small" /> },
  { id: "colors", label: "列表配色", icon: <PaletteIcon fontSize="small" /> },
];

interface SettingsDialogProps {
  open: boolean;
  onClose: () => void;
  status: StatusInfo | null;
  port: number;
  onPortChange: (p: number) => void;
  colorRules: ColorRule[];
  onColorRulesChange: (r: ColorRule[]) => void;
}

export function SettingsDialog(props: SettingsDialogProps) {
  const { open, onClose } = props;
  const [section, setSection] = useState<Section>("general");
  const [toast, setToast] = useState("");

  return (
    <Dialog open={open} onClose={onClose} maxWidth="md" fullWidth
      PaperProps={{ sx: { height: "78vh" } }}>
      <Box sx={{ display: "flex", alignItems: "center", px: 2, py: 1, borderBottom: 1, borderColor: "divider" }}>
        <Typography variant="subtitle1" sx={{ fontWeight: 700, flex: 1 }}>程序设置</Typography>
        <IconButton size="small" onClick={onClose}><CloseIcon fontSize="small" /></IconButton>
      </Box>
      <Box sx={{ display: "flex", flex: 1, minHeight: 0 }}>
        <List sx={{ width: 160, flexShrink: 0, borderRight: 1, borderColor: "divider", py: 1 }}>
          {NAV.map((n) => (
            <ListItemButton key={n.id} selected={section === n.id} onClick={() => setSection(n.id)}
              sx={{ gap: 1, mx: 1, borderRadius: 1, mb: 0.5 }}>
              {n.icon}
              <Typography variant="body2">{n.label}</Typography>
            </ListItemButton>
          ))}
        </List>
        <Box sx={{ flex: 1, overflow: "auto", p: 2, minWidth: 0 }}>
          {section === "general" && <GeneralPanel {...props} notify={setToast} />}
          {section === "cert" && <CertPanel status={props.status} notify={setToast} />}
          {section === "process" && <ProcessPanel status={props.status} notify={setToast} />}
          {section === "colors" && (
            <ColorsPanel rules={props.colorRules} onChange={props.onColorRulesChange} />
          )}
        </Box>
      </Box>
      <Snackbar open={!!toast} autoHideDuration={4000} onClose={() => setToast("")} message={toast}
        anchorOrigin={{ vertical: "bottom", horizontal: "center" }} />
    </Dialog>
  );
}

function GeneralPanel({
  status,
  port,
  onPortChange,
  notify,
}: SettingsDialogProps & { notify: (s: string) => void }) {
  const [opts, setOpts] = useState<EngineOptions>(status?.options ?? defaultEngineOptions);
  useEffect(() => {
    if (status?.options) setOpts(status.options);
  }, [status?.running]);

  const update = (patch: Partial<EngineOptions>) => {
    const next = { ...opts, ...patch };
    setOpts(next);
    applyOptions(next).catch((e) => notify(String(e)));
  };

  const toggles: { key: keyof EngineOptions; label: string }[] = [
    { key: "randomTLS", label: "随机 TLS 指纹" },
    { key: "disableTCP", label: "禁用 TCP" },
    { key: "disableUDP", label: "禁用 UDP" },
    { key: "noBrowserCache", label: "禁止浏览器缓存" },
    { key: "authMode", label: "开启身份验证模式" },
  ];

  return (
    <Box>
      <Typography variant="overline" color="text.secondary">基本</Typography>
      <Stack direction="row" spacing={1} alignItems="center" sx={{ my: 1 }}>
        <TextField label="程序工作端口" size="small" type="number" value={port}
          onChange={(e) => onPortChange(parseInt(e.target.value, 10) || 0)}
          sx={{ width: 160 }} helperText="启动前设置;运行中修改需重启抓包" />
      </Stack>
      <Divider sx={{ my: 1.5 }} />
      <Typography variant="overline" color="text.secondary">开关</Typography>
      <Box sx={{ display: "flex", flexWrap: "wrap", gap: 1 }}>
        {toggles.map((t) => (
          <FormControlLabel key={t.key}
            control={<Checkbox size="small" checked={!!opts[t.key]} onChange={(e) => update({ [t.key]: e.target.checked } as Partial<EngineOptions>)} />}
            label={t.label} />
        ))}
      </Box>
      {opts.authMode && (
        <Stack direction="row" spacing={1} sx={{ mt: 1 }}>
          <TextField label="账号" size="small" value={opts.authUser}
            onChange={(e) => setOpts({ ...opts, authUser: e.target.value })}
            onBlur={() => update({})} />
          <TextField label="密码" size="small" value={opts.authPass}
            onChange={(e) => setOpts({ ...opts, authPass: e.target.value })}
            onBlur={() => update({})} />
        </Stack>
      )}
      <Typography variant="caption" color="text.disabled" sx={{ display: "block", mt: 2 }}>
        开关在抓包运行时即时生效;未运行时保存,启动后自动应用。
      </Typography>
    </Box>
  );
}

function CertPanel({ status, notify }: { status: StatusInfo | null; notify: (s: string) => void }) {
  const [pwd, setPwd] = useState("");
  const running = status?.running ?? false;
  const run = (p: Promise<unknown>, ok?: (v: unknown) => string) =>
    p.then((v) => notify(ok ? ok(v) : "完成")).catch((e) => notify(String(e)));

  return (
    <Box>
      {!running && <Chip color="warning" size="small" label="请先在工具栏启动抓包" sx={{ mb: 1.5 }} />}
      <Typography variant="overline" color="text.secondary">根证书</Typography>
      <Stack direction="row" spacing={1} sx={{ my: 1, flexWrap: "wrap" }}>
        <Button variant="contained" disabled={!running}
          onClick={() => run(installCert(), (v) => `已处理:${v || "证书已安装"}`)}>安装证书</Button>
        <Button variant="outlined" disabled={!running}
          onClick={() => run(exportCertToFile(), (v) => (v ? `已导出:${v}` : "已取消"))}>导出证书 (.cer)</Button>
      </Stack>
      <Typography variant="caption" color="text.disabled">
        安装/使用证书属用户显式授权操作;不会静默安装,亦不绕过任何系统安全提示。
      </Typography>
      <Divider sx={{ my: 2 }} />
      <Typography variant="overline" color="text.secondary">使用自定义证书 (P12 / PFX)</Typography>
      <Stack direction="row" spacing={1} sx={{ my: 1 }} alignItems="center">
        <TextField label="P12 密码" size="small" type="password" value={pwd}
          onChange={(e) => setPwd(e.target.value)} sx={{ width: 200 }} />
        <Button variant="contained" disabled={!running}
          onClick={() => run(importRootP12(pwd), (v) => (v ? `已载入根证书:${v}` : "已取消"))}>
          选择并载入
        </Button>
      </Stack>
    </Box>
  );
}

const DRIVERS = ["Proxifier", "NFAPI (默认)", "Tun (WinDivert)"];

function ProcessPanel({ status, notify }: { status: StatusInfo | null; notify: (s: string) => void }) {
  const running = status?.running ?? false;
  const [mode, setMode] = useState(status?.driverMode ?? 1);
  const [name, setName] = useState("");
  const driverOn = status?.driverOn ?? false;
  const names = status?.processNames ?? [];
  const captureAll = status?.captureAll ?? false;
  useEffect(() => {
    if (status) setMode(status.driverMode);
  }, [status?.driverMode]);

  const run = (p: Promise<unknown>, ok = "完成") => p.then(() => notify(ok)).catch((e) => notify(String(e)));

  return (
    <Box>
      {!running && <Chip color="warning" size="small" label="请先在工具栏启动抓包" sx={{ mb: 1.5 }} />}
      <Typography variant="overline" color="text.secondary">驱动 (进程级捕获)</Typography>
      <Stack direction="row" spacing={1} sx={{ my: 1 }} alignItems="center">
        <Select size="small" value={mode} onChange={(e) => setMode(Number(e.target.value))} sx={{ width: 200 }} disabled={driverOn}>
          {DRIVERS.map((d, i) => <MenuItem key={i} value={i}>{d}</MenuItem>)}
        </Select>
        {!driverOn ? (
          <Button variant="contained" disabled={!running} onClick={() => run(openDriver(mode), "驱动已启动")}>加载驱动</Button>
        ) : (
          <Button variant="outlined" color="error" onClick={() => run(closeDriver(), "驱动已卸载")}>卸载驱动</Button>
        )}
        <Chip size="small" label={driverOn ? `运行中:${DRIVERS[status?.driverMode ?? 1]}` : "未加载"}
          color={driverOn ? "success" : "default"} variant={driverOn ? "filled" : "outlined"} />
      </Stack>
      <Typography variant="caption" color="text.disabled">驱动模式通常需要管理员权限;默认 NFAPI。</Typography>
      <Divider sx={{ my: 2 }} />
      <Typography variant="overline" color="text.secondary">进程过滤</Typography>
      <FormControlLabel sx={{ display: "block" }}
        control={<Checkbox size="small" checked={captureAll} onChange={(e) => run(setCaptureAllProcess(e.target.checked))} />}
        label="捕获全部进程 (忽略下方进程名)" />
      <Stack direction="row" spacing={1} sx={{ my: 1 }}>
        <TextField label="进程名 (如 chrome.exe)" size="small" value={name}
          onChange={(e) => setName(e.target.value)} sx={{ width: 220 }} />
        <Button startIcon={<AddIcon />} variant="contained" disabled={!name}
          onClick={() => { run(processAddName(name), `已添加 ${name}`); setName(""); }}>添加</Button>
      </Stack>
      <Stack direction="row" spacing={0.5} sx={{ flexWrap: "wrap", gap: 0.5 }}>
        {names.length === 0 && <Typography variant="caption" color="text.disabled">未添加进程</Typography>}
        {names.map((n) => (
          <Chip key={n} label={n} size="small" onDelete={() => run(processDelName(n), `已移除 ${n}`)}
            deleteIcon={<DeleteOutlineIcon />} />
        ))}
      </Stack>
    </Box>
  );
}

function ColorsPanel({ rules, onChange }: { rules: ColorRule[]; onChange: (r: ColorRule[]) => void }) {
  const setColor = (id: string, key: "dark" | "light", value: string) => {
    const next = rules.map((r) => (r.id === id ? { ...r, [key]: value } : r));
    onChange(next);
    saveColorRules(next);
  };
  const reset = () => {
    const def = defaultColorRules.map((r) => ({ ...r }));
    onChange(def);
    saveColorRules(def);
  };
  return (
    <Box>
      <Stack direction="row" alignItems="center" sx={{ mb: 1 }}>
        <Typography variant="overline" color="text.secondary" sx={{ flex: 1 }}>列表配色</Typography>
        <Button size="small" startIcon={<RestartAltIcon />} onClick={reset}>恢复默认</Button>
      </Stack>
      <Box sx={{ display: "grid", gridTemplateColumns: "120px 90px 90px 1fr", gap: 0.5, fontSize: 12 }}>
        <HeadCell>名称</HeadCell><HeadCell>深色主题</HeadCell><HeadCell>浅色主题</HeadCell><HeadCell>说明</HeadCell>
        {rules.map((r) => (
          <Box key={r.id} sx={{ display: "contents" }}>
            <Box sx={{ display: "flex", alignItems: "center", py: 0.5 }}>{r.name}</Box>
            <Box sx={{ display: "flex", alignItems: "center" }}>
              <input type="color" value={r.dark} onChange={(e) => setColor(r.id, "dark", e.target.value)}
                style={{ width: 72, height: 22, border: "none", background: "none", cursor: "pointer" }} />
            </Box>
            <Box sx={{ display: "flex", alignItems: "center" }}>
              <input type="color" value={r.light} onChange={(e) => setColor(r.id, "light", e.target.value)}
                style={{ width: 72, height: 22, border: "none", background: "none", cursor: "pointer" }} />
            </Box>
            <Box sx={{ display: "flex", alignItems: "center", color: "text.secondary" }}>{r.desc}</Box>
          </Box>
        ))}
      </Box>
    </Box>
  );
}

function HeadCell({ children }: { children: React.ReactNode }) {
  return (
    <Box sx={{ fontWeight: 700, color: "text.secondary", borderBottom: 1, borderColor: "divider", pb: 0.5 }}>
      {children}
    </Box>
  );
}
