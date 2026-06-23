import { useEffect, useState, type ReactNode } from "react";
import { Box, Chip, MenuItem, Select, Stack, Tab, Tabs, Typography } from "@mui/material";
import type { BlobRef, Decryptor, Session, TLSInfo } from "../types";
import {
  bytesToUint8,
  decryptSessionBody,
  getBody,
  getSession,
  listDecryptors,
} from "../api/bindings";
import { formatBytes, formatDuration, statusColor } from "../format";
import { MonoFont } from "../theme";

const MAX_INLINE = 1024 * 1024; // 1MB: above this, body is loaded on demand

interface DetailPanelProps {
  sessionId: number | null;
}

export function DetailPanel({ sessionId }: DetailPanelProps) {
  const [session, setSession] = useState<Session | null>(null);
  const [tab, setTab] = useState(0);
  const [decryptors, setDecryptors] = useState<Decryptor[]>([]);
  const [decryptor, setDecryptor] = useState(""); // "" = 内置(default)

  useEffect(() => {
    let alive = true;
    if (sessionId == null) {
      setSession(null);
      return;
    }
    getSession(sessionId)
      .then((s) => alive && setSession(s))
      .catch(() => undefined);
    // re-read scripts dir on each session view (per spec)
    listDecryptors()
      .then((d) => alive && setDecryptors(d))
      .catch(() => undefined);
    return () => {
      alive = false;
    };
  }, [sessionId]);

  if (sessionId == null || !session) {
    return (
      <Box
        sx={{
          height: "100%",
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          color: "text.disabled",
          fontSize: 13,
        }}
      >
        选择左侧会话查看详情
      </Box>
    );
  }

  return (
    <Box sx={{ display: "flex", flexDirection: "column", height: "100%", minHeight: 0 }}>
      <Tabs
        value={tab}
        onChange={(_, v) => setTab(v)}
        variant="scrollable"
        sx={{ minHeight: 36, borderBottom: 1, borderColor: "divider" }}
      >
        <Tab label="概览" sx={{ minHeight: 36 }} />
        <Tab label="请求" sx={{ minHeight: 36 }} />
        <Tab label="响应" sx={{ minHeight: 36 }} />
        <Tab label="TLS" sx={{ minHeight: 36 }} />
      </Tabs>
      <Box sx={{ flex: 1, overflow: "auto", minHeight: 0, p: 1 }}>
        {tab === 0 && <Overview session={session} />}
        {(tab === 1 || tab === 2) && (
          <DecryptorBar
            decryptors={decryptors}
            value={decryptor}
            onChange={setDecryptor}
            onRefresh={() => listDecryptors().then(setDecryptors).catch(() => undefined)}
          />
        )}
        {tab === 1 && (
          <MessageView headers={session.reqHeaders} bodyRef={session.reqBody} title="请求体"
            sessionId={session.id} which="req" decryptor={decryptor} />
        )}
        {tab === 2 && (
          <MessageView headers={session.respHeaders} bodyRef={session.respBody} title="响应体"
            sessionId={session.id} which="resp" decryptor={decryptor} />
        )}
        {tab === 3 && <TLSView tls={session.tls} />}
      </Box>
    </Box>
  );
}

function DecryptorBar({
  decryptors,
  value,
  onChange,
  onRefresh,
}: {
  decryptors: Decryptor[];
  value: string;
  onChange: (v: string) => void;
  onRefresh: () => void;
}) {
  return (
    <Stack direction="row" spacing={1} alignItems="center" sx={{ mb: 1 }}>
      <Typography variant="caption" color="text.secondary">解密方式</Typography>
      <Select size="small" value={value} onChange={(e) => onChange(e.target.value)}
        onOpen={onRefresh} sx={{ minWidth: 200, fontSize: 12 }}>
        <MenuItem value="">内置(默认)</MenuItem>
        {decryptors.map((d) => (
          <MenuItem key={d.file} value={d.file} disabled={!d.ok}
            sx={{ color: d.ok ? undefined : "error.main", fontSize: 12 }}
            title={d.ok ? d.desc : d.err}>
            {d.name}{d.ok ? "" : "  (无法使用)"}
          </MenuItem>
        ))}
      </Select>
    </Stack>
  );
}

function Row({ label, value }: { label: string; value?: ReactNode }) {
  if (value === undefined || value === null || value === "") return null;
  return (
    <Box sx={{ display: "flex", gap: 1, py: 0.25 }}>
      <Box sx={{ width: 96, color: "text.disabled", flexShrink: 0, fontSize: 12 }}>{label}</Box>
      <Box sx={{ fontFamily: MonoFont, fontSize: 12, wordBreak: "break-all" }}>{value}</Box>
    </Box>
  );
}

function Overview({ session }: { session: Session }) {
  return (
    <Box>
      <Stack direction="row" spacing={1} sx={{ mb: 1, flexWrap: "wrap" }}>
        <Chip size="small" label={session.kind.toUpperCase()} />
        {session.method && <Chip size="small" label={session.method} />}
        {session.status ? (
          <Chip size="small" label={session.status} variant="outlined"
            sx={{ color: statusColor(session.status), borderColor: statusColor(session.status) }} />
        ) : null}
        {session.error && <Chip size="small" color="error" label={session.error} />}
        {session.tls && !session.tls.decryptable && <Chip size="small" color="warning" label="未解密" />}
      </Stack>
      <Row label="URL" value={session.url} />
      <Row label="协议" value={session.proto} />
      <Row label="耗时" value={formatDuration(session.durationMs)} />
      <Row label="进程" value={session.processName ? `${session.processName} (PID ${session.pid})` : undefined} />
      <Row label="客户端" value={session.clientIp || session.localAddr} />
      <Row label="远端" value={session.remoteAddr} />
      <Row label="请求大小" value={formatBytes(session.reqSize)} />
      <Row label="响应大小" value={formatBytes(session.respSize)} />
      <Row label="类型" value={session.mimeType} />
      {session.subMsgCount ? <Row label="子消息" value={session.subMsgCount} /> : null}
    </Box>
  );
}

function HeadersTable({ headers }: { headers?: Record<string, string[]> }) {
  if (!headers || Object.keys(headers).length === 0)
    return <Typography sx={{ color: "text.disabled", fontSize: 12 }}>无 Header</Typography>;
  return (
    <Box sx={{ mb: 1 }}>
      {Object.entries(headers).map(([k, vs]) => (
        <Box key={k} sx={{ display: "flex", gap: 1, py: 0.2 }}>
          <Box sx={{ color: "primary.main", fontFamily: MonoFont, fontSize: 12, flexShrink: 0 }}>{k}:</Box>
          <Box sx={{ fontFamily: MonoFont, fontSize: 12, wordBreak: "break-all" }}>{vs.join(", ")}</Box>
        </Box>
      ))}
    </Box>
  );
}

function MessageView({
  headers,
  bodyRef,
  title,
  sessionId,
  which,
  decryptor,
}: {
  headers?: Record<string, string[]>;
  bodyRef?: BlobRef;
  title: string;
  sessionId: number;
  which: "req" | "resp";
  decryptor: string;
}) {
  return (
    <Box>
      <Typography variant="overline" color="text.secondary">Headers</Typography>
      <HeadersTable headers={headers} />
      <Typography variant="overline" color="text.secondary">
        {title}{decryptor ? " (Lua 解密)" : ""}
      </Typography>
      <BodyView bodyRef={bodyRef} sessionId={sessionId} which={which} decryptor={decryptor} />
    </Box>
  );
}

function BodyView({
  bodyRef,
  sessionId,
  which,
  decryptor,
}: {
  bodyRef?: BlobRef;
  sessionId: number;
  which: "req" | "resp";
  decryptor: string;
}) {
  const [text, setText] = useState("");
  const [loaded, setLoaded] = useState(false);

  useEffect(() => {
    let alive = true;
    setText("");
    setLoaded(false);
    if (!bodyRef || bodyRef.size === 0) return;
    if (decryptor) {
      decryptSessionBody(decryptor, sessionId, which)
        .then((arr) => {
          if (alive) {
            setText(decodeToText(bytesToUint8(arr)));
            setLoaded(true);
          }
        })
        .catch((e) => alive && (setText("[解密失败] " + String(e)), setLoaded(true)));
      return () => {
        alive = false;
      };
    }
    if (bodyRef.size > MAX_INLINE) return; // wait for manual load
    load(bodyRef).then((t) => {
      if (alive) {
        setText(t);
        setLoaded(true);
      }
    });
    return () => {
      alive = false;
    };
  }, [bodyRef?.key, decryptor, sessionId, which]);

  if (!bodyRef || bodyRef.size === 0)
    return <Typography sx={{ color: "text.disabled", fontSize: 12 }}>无内容</Typography>;

  if (!decryptor && bodyRef.size > MAX_INLINE && !loaded) {
    return (
      <Typography sx={{ fontSize: 12 }}>
        体积较大 ({formatBytes(bodyRef.size)}) —{" "}
        <a
          href="#"
          onClick={(e) => {
            e.preventDefault();
            load(bodyRef, MAX_INLINE).then((t) => {
              setText(t);
              setLoaded(true);
            });
          }}
        >
          加载前 {formatBytes(MAX_INLINE)}
        </a>
      </Typography>
    );
  }

  return (
    <Box
      component="pre"
      sx={{
        m: 0,
        p: 1,
        bgcolor: "rgba(128,128,128,0.12)",
        borderRadius: 1,
        fontFamily: MonoFont,
        fontSize: 12,
        whiteSpace: "pre-wrap",
        wordBreak: "break-all",
        maxHeight: "58vh",
        overflow: "auto",
      }}
    >
      {text}
    </Box>
  );
}

function decodeToText(bytes: Uint8Array): string {
  const decoded = new TextDecoder("utf-8", { fatal: false }).decode(bytes);
  let bad = 0;
  for (let i = 0; i < Math.min(decoded.length, 2000); i++) {
    if (decoded.charCodeAt(i) === 0xfffd) bad++;
  }
  if (bad > 20) {
    return (
      "[二进制内容,十六进制预览]\n" +
      Array.from(bytes.slice(0, 4096))
        .map((b) => b.toString(16).padStart(2, "0"))
        .join(" ")
    );
  }
  return decoded;
}

async function load(ref: BlobRef, max?: number): Promise<string> {
  const len = max ? Math.min(max, ref.size) : ref.size;
  return decodeToText(bytesToUint8(await getBody(ref.key, 0, len)));
}

function TLSView({ tls }: { tls?: TLSInfo }) {
  if (!tls)
    return <Typography sx={{ color: "text.disabled", fontSize: 12 }}>无 TLS 信息</Typography>;
  return (
    <Box>
      <Row label="SNI" value={tls.sni} />
      <Row label="ALPN" value={tls.alpn} />
      <Row label="版本" value={tls.version} />
      <Row label="Cipher" value={tls.cipher} />
      <Row label="JA3" value={tls.ja3} />
      <Row label="JA3S" value={tls.ja3s} />
      <Row label="可解密" value={tls.decryptable ? "是" : "否"} />
      <Row label="诊断" value={tls.diagnostic} />
      {!tls.version && (
        <Typography sx={{ color: "text.disabled", fontSize: 11, mt: 1 }}>
          注:JA3 / 版本 / cipher 等下游握手指纹为「需新建」能力,后续阶段补齐。
        </Typography>
      )}
    </Box>
  );
}
