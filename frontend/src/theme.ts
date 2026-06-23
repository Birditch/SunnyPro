import { createTheme, type Theme } from "@mui/material/styles";

export type ThemeMode = "light" | "dark";

/** Monospace font stack for raw/hex/body views. */
export const MonoFont = '"JetBrains Mono", "Cascadia Code", "Consolas", monospace';

/** Build the professional "devtools" theme for the given mode. */
export function makeTheme(mode: ThemeMode): Theme {
  const dark = mode === "dark";
  return createTheme({
    palette: {
      mode,
      primary: { main: dark ? "#4FC3F7" : "#0277BD" },
      secondary: { main: dark ? "#FFB74D" : "#EF6C00" },
      background: dark
        ? { default: "#16181D", paper: "#1E2127" }
        : { default: "#F4F6F9", paper: "#FFFFFF" },
      success: { main: dark ? "#66BB6A" : "#2E7D32" },
      warning: { main: dark ? "#FFA726" : "#ED6C02" },
      error: { main: dark ? "#EF5350" : "#D32F2F" },
      divider: dark ? "rgba(255,255,255,0.08)" : "rgba(0,0,0,0.10)",
    },
    shape: { borderRadius: 6 },
    typography: {
      fontFamily: '"Inter", "Segoe UI", system-ui, -apple-system, sans-serif',
      fontSize: 13,
    },
    components: {
      MuiCssBaseline: {
        styleOverrides: {
          "html, body, #root": { height: "100%", margin: 0 },
          "::-webkit-scrollbar": { width: 10, height: 10 },
          "::-webkit-scrollbar-thumb": {
            background: dark ? "rgba(255,255,255,0.18)" : "rgba(0,0,0,0.22)",
            borderRadius: 8,
          },
          "::-webkit-scrollbar-track": { background: "transparent" },
        },
      },
      MuiButton: { defaultProps: { disableElevation: true, size: "small" } },
      MuiTooltip: { defaultProps: { arrow: true } },
    },
  });
}

/** Accent colour for the running/capturing state strip (matches the reference UI). */
export const CaptureAccent = "#EF5350";
