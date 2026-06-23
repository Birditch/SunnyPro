// Typed thin wrappers over the Wails-generated Go bindings + event stream.
// All capture/decrypt/storage work happens in Go; this is display/interaction only.
import * as App from "../../wailsjs/go/main/App";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import type {
  Session,
  Summary,
  Page,
  StatusInfo,
  Filter,
  SubMessage,
  EngineOptions,
  Decryptor,
} from "../types";

export const startCapture = (port: number): Promise<void> =>
  App.StartCapture(port);
export const stopCapture = (): Promise<void> => App.StopCapture();
export const setSystemProxy = (on: boolean): Promise<void> =>
  App.SetSystemProxy(on);
export const getStatus = (): Promise<StatusInfo> =>
  App.GetStatus() as unknown as Promise<StatusInfo>;
export const installCert = (): Promise<string> => App.InstallCert();
export const exportCert = (): Promise<string> => App.ExportCert();
export const clearSessions = (): Promise<void> => App.ClearSessions();

// ---- Settings ----
export const applyOptions = (o: EngineOptions): Promise<void> =>
  App.ApplyOptions(o as never);
export const exportCertToFile = (): Promise<string> => App.ExportCertToFile();
export const importRootP12 = (password: string): Promise<string> =>
  App.ImportRootP12(password);
export const openDriver = (mode: number): Promise<void> => App.OpenDriver(mode);
export const closeDriver = (): Promise<void> => App.CloseDriver();
export const processAddName = (name: string): Promise<void> =>
  App.ProcessAddName(name);
export const processDelName = (name: string): Promise<void> =>
  App.ProcessDelName(name);
export const setCaptureAllProcess = (on: boolean): Promise<void> =>
  App.SetCaptureAllProcess(on);

// ---- Decryption ----
export const listDecryptors = (): Promise<Decryptor[]> =>
  App.ListDecryptors() as unknown as Promise<Decryptor[]>;
export const decryptSessionBody = (
  name: string,
  id: number,
  which: "req" | "resp"
): Promise<number[]> => App.DecryptSessionBody(name, id, which);

export const listSessions = (
  cursor: number,
  limit: number,
  filter: Filter
): Promise<Page> =>
  App.ListSessions(cursor, limit, filter as never) as unknown as Promise<Page>;

export const getSession = (id: number): Promise<Session | null> =>
  App.GetSession(id) as unknown as Promise<Session | null>;

export const getBody = (
  key: string,
  offset: number,
  length: number
): Promise<number[]> => App.GetBody(key, offset, length);

export const getSubMessages = (
  id: number,
  offset: number,
  limit: number
): Promise<{ items: SubMessage[]; total: number }> =>
  App.GetSubMessages(id, offset, limit) as unknown as Promise<{
    items: SubMessage[];
    total: number;
  }>;

/** Subscribe to coalesced summary batches pushed from the Go event hub. */
export const onSessionsChanged = (
  cb: (batch: Summary[]) => void
): (() => void) =>
  EventsOn("sessions:changed", (batch: Summary[]) => cb(batch || []));

/** Convert a Go []byte (delivered as number[]) into a Uint8Array. */
export const bytesToUint8 = (arr: number[] | null): Uint8Array =>
  Uint8Array.from(arr || []);
