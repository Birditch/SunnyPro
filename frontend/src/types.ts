// Frontend-facing types mirroring the Go model (src/model/session.go).
// Kept as plain interfaces (not the generated classes) so event payloads —
// which arrive as raw JSON — are used directly without re-instantiation.

export type Kind = "http" | "ws" | "tcp" | "udp";
export type SessionState =
  | "capturing"
  | "complete"
  | "error"
  | "blocked"
  | "tunneled";

export interface BlobRef {
  key: string;
  size: number;
  sha256?: string;
  encoding?: string;
}

export interface TLSInfo {
  sni?: string;
  alpn?: string;
  version?: string;
  cipher?: string;
  ja3?: string;
  ja3s?: string;
  issuer?: string;
  san?: string[];
  notAfter?: number;
  decryptable: boolean;
  diagnostic?: string;
}

/** Lightweight list row (matches model.Summary). */
export interface Summary {
  id: number;
  kind: Kind;
  time: number;
  durationMs: number;
  pid: number;
  processName?: string;
  clientIp?: string;
  remoteAddr?: string;
  method?: string;
  url?: string;
  host?: string;
  path?: string;
  scheme?: string;
  proto?: string;
  status?: number;
  mimeType?: string;
  reqSize: number;
  respSize: number;
  tlsState?: string;
  subMsgCount?: number;
  note?: string;
  color?: string;
  error?: string;
  state: SessionState;
  hasReqBody: boolean;
  hasRespBody: boolean;
}

/** Full detail record (matches model.Session). */
export interface Session extends Summary {
  localAddr?: string;
  reqHeaders?: Record<string, string[]>;
  respHeaders?: Record<string, string[]>;
  reqBody?: BlobRef;
  respBody?: BlobRef;
  tls?: TLSInfo;
}

export interface SubMessage {
  sessionId: number;
  seq: number;
  time: number;
  direction: "up" | "down";
  opcode?: number;
  length: number;
  body?: BlobRef;
  preview?: string;
}

export interface Stats {
  sessions: number;
  subMsgs: number;
  blobs: number;
  blobBytes: number;
}

export interface EngineOptions {
  randomTLS: boolean;
  disableTCP: boolean;
  disableUDP: boolean;
  noBrowserCache: boolean;
  authMode: boolean;
  authUser: string;
  authPass: string;
}

export const defaultEngineOptions: EngineOptions = {
  randomTLS: false,
  disableTCP: false,
  disableUDP: false,
  noBrowserCache: false,
  authMode: false,
  authUser: "",
  authPass: "",
};

export interface StatusInfo {
  running: boolean;
  port: number;
  proxyEnabled: boolean;
  options: EngineOptions;
  driverOn: boolean;
  driverMode: number;
  captureAll: boolean;
  processNames: string[];
  stats: Stats;
}

export interface Filter {
  kinds?: Kind[];
  method?: string;
  host?: string;
  statusMin?: number;
  statusMax?: number;
  mimeContains?: string;
  process?: string;
  pid?: number;
  text?: string;
}

export interface Page {
  items: Summary[];
  total: number;
  nextCursor: number;
  hasMore: boolean;
}

/** A Lua decryptor script (matches luadec.Script). ok=false -> red & disabled. */
export interface Decryptor {
  name: string;
  file: string;
  desc: string;
  ok: boolean;
  err: string;
}
