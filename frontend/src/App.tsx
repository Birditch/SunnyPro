import { useMemo, useState } from "react";
import { Box, CssBaseline, ThemeProvider } from "@mui/material";
import { AppToolbar } from "./components/AppToolbar";
import { SessionTable } from "./components/SessionTable";
import { DetailPanel } from "./components/DetailPanel";
import { StatusBarView } from "./components/StatusBarView";
import { SettingsDialog } from "./components/SettingsDialog";
import { useSessions } from "./hooks/useSessions";
import { useStatus } from "./hooks/useStatus";
import { CaptureAccent, makeTheme, type ThemeMode } from "./theme";
import { loadColorRules, type ColorRule } from "./colors";

const THEME_KEY = "sunnypro-theme";

export default function App() {
  const [mode, setMode] = useState<ThemeMode>(
    () => (localStorage.getItem(THEME_KEY) as ThemeMode) || "dark"
  );
  const theme = useMemo(() => makeTheme(mode), [mode]);
  const toggleMode = () =>
    setMode((m) => {
      const next: ThemeMode = m === "dark" ? "light" : "dark";
      localStorage.setItem(THEME_KEY, next);
      return next;
    });

  const { rows, clear } = useSessions();
  const status = useStatus();
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [filter, setFilter] = useState("");
  const [port, setPort] = useState(2080);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [colorRules, setColorRules] = useState<ColorRule[]>(() => loadColorRules());
  const running = status?.running ?? false;

  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <Box sx={{ display: "flex", height: "100vh", overflow: "hidden" }}>
        {/* Left accent strip — red while capturing (cf. reference UI). */}
        <Box
          sx={{
            width: 3,
            flexShrink: 0,
            bgcolor: running ? CaptureAccent : "divider",
            transition: "background-color .3s",
          }}
        />
        <Box sx={{ flex: 1, display: "flex", flexDirection: "column", minWidth: 0 }}>
          <AppToolbar
            status={status}
            filter={filter}
            onFilterChange={setFilter}
            onClear={() => {
              clear();
              setSelectedId(null);
            }}
            port={port}
            onPortChange={setPort}
            onOpenSettings={() => setSettingsOpen(true)}
          />
          <Box sx={{ flex: 1, display: "flex", minHeight: 0 }}>
            <Box sx={{ flex: 1, minWidth: 0, borderRight: 1, borderColor: "divider" }}>
              <SessionTable
                rows={rows}
                filter={filter}
                selectedId={selectedId}
                onSelect={setSelectedId}
                colorRules={colorRules}
                mode={mode}
              />
            </Box>
            <Box sx={{ width: 480, flexShrink: 0, minWidth: 0 }}>
              <DetailPanel sessionId={selectedId} />
            </Box>
          </Box>
          <StatusBarView
            status={status}
            total={rows.length}
            mode={mode}
            onToggleMode={toggleMode}
          />
        </Box>
      </Box>
      <SettingsDialog
        open={settingsOpen}
        onClose={() => setSettingsOpen(false)}
        status={status}
        port={port}
        onPortChange={setPort}
        colorRules={colorRules}
        onColorRulesChange={setColorRules}
      />
    </ThemeProvider>
  );
}
