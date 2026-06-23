import { useState } from "react";
import { Box } from "@mui/material";
import { AppToolbar } from "./components/AppToolbar";
import { SessionTable } from "./components/SessionTable";
import { DetailPanel } from "./components/DetailPanel";
import { StatusBarView } from "./components/StatusBarView";
import { useSessions } from "./hooks/useSessions";
import { useStatus } from "./hooks/useStatus";

export default function App() {
  const { rows, clear } = useSessions();
  const status = useStatus();
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const [filter, setFilter] = useState("");

  return (
    <Box sx={{ display: "flex", flexDirection: "column", height: "100vh", overflow: "hidden" }}>
      <AppToolbar
        status={status}
        filter={filter}
        onFilterChange={setFilter}
        onClear={() => {
          clear();
          setSelectedId(null);
        }}
      />
      <Box sx={{ flex: 1, display: "flex", minHeight: 0 }}>
        <Box sx={{ flex: 1, minWidth: 0, borderRight: 1, borderColor: "divider" }}>
          <SessionTable
            rows={rows}
            filter={filter}
            selectedId={selectedId}
            onSelect={setSelectedId}
          />
        </Box>
        <Box sx={{ width: 480, flexShrink: 0, minWidth: 0 }}>
          <DetailPanel sessionId={selectedId} />
        </Box>
      </Box>
      <StatusBarView status={status} total={rows.length} />
    </Box>
  );
}
