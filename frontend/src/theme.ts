import { createTheme } from "@mui/material/styles";

// Professional dark "devtools" theme. A light variant can be derived later.
export const DarkTheme = createTheme({
  palette: {
    mode: "dark",
    primary: { main: "#4FC3F7" },
    secondary: { main: "#FFB74D" },
    background: { default: "#16181D", paper: "#1E2127" },
    success: { main: "#66BB6A" },
    warning: { main: "#FFA726" },
    error: { main: "#EF5350" },
    divider: "rgba(255,255,255,0.08)",
  },
  shape: { borderRadius: 6 },
  typography: {
    fontFamily:
      '"Inter", "Segoe UI", system-ui, -apple-system, sans-serif',
    fontSize: 13,
  },
  components: {
    MuiCssBaseline: {
      styleOverrides: {
        "html, body, #root": { height: "100%", margin: 0 },
        "::-webkit-scrollbar": { width: 10, height: 10 },
        "::-webkit-scrollbar-thumb": {
          background: "rgba(255,255,255,0.18)",
          borderRadius: 8,
        },
        "::-webkit-scrollbar-track": { background: "transparent" },
      },
    },
    MuiButton: { defaultProps: { disableElevation: true, size: "small" } },
    MuiTooltip: { defaultProps: { arrow: true } },
  },
});

/** Monospace font stack for raw/hex/body views. */
export const MonoFont =
  '"JetBrains Mono", "Cascadia Code", "Consolas", monospace';
