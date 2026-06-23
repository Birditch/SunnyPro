export namespace engine {
	
	export class Options {
	    randomTLS: boolean;
	    disableTCP: boolean;
	    disableUDP: boolean;
	    noBrowserCache: boolean;
	    authMode: boolean;
	    authUser: string;
	    authPass: string;
	
	    static createFrom(source: any = {}) {
	        return new Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.randomTLS = source["randomTLS"];
	        this.disableTCP = source["disableTCP"];
	        this.disableUDP = source["disableUDP"];
	        this.noBrowserCache = source["noBrowserCache"];
	        this.authMode = source["authMode"];
	        this.authUser = source["authUser"];
	        this.authPass = source["authPass"];
	    }
	}

}

export namespace luadec {
	
	export class Script {
	    name: string;
	    file: string;
	    desc: string;
	    ok: boolean;
	    err: string;
	
	    static createFrom(source: any = {}) {
	        return new Script(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.file = source["file"];
	        this.desc = source["desc"];
	        this.ok = source["ok"];
	        this.err = source["err"];
	    }
	}

}

export namespace main {
	
	export class StatusInfo {
	    running: boolean;
	    port: number;
	    proxyEnabled: boolean;
	    options: engine.Options;
	    driverOn: boolean;
	    driverMode: number;
	    captureAll: boolean;
	    processNames: string[];
	    stats: store.Stats;
	
	    static createFrom(source: any = {}) {
	        return new StatusInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.port = source["port"];
	        this.proxyEnabled = source["proxyEnabled"];
	        this.options = this.convertValues(source["options"], engine.Options);
	        this.driverOn = source["driverOn"];
	        this.driverMode = source["driverMode"];
	        this.captureAll = source["captureAll"];
	        this.processNames = source["processNames"];
	        this.stats = this.convertValues(source["stats"], store.Stats);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SubPageResult {
	    items: model.SubMessage[];
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new SubPageResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], model.SubMessage);
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace model {
	
	export class BlobRef {
	    key: string;
	    size: number;
	    sha256?: string;
	    encoding?: string;
	
	    static createFrom(source: any = {}) {
	        return new BlobRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.size = source["size"];
	        this.sha256 = source["sha256"];
	        this.encoding = source["encoding"];
	    }
	}
	export class Filter {
	    kinds?: string[];
	    method?: string;
	    host?: string;
	    statusMin?: number;
	    statusMax?: number;
	    mimeContains?: string;
	    process?: string;
	    pid?: number;
	    text?: string;
	
	    static createFrom(source: any = {}) {
	        return new Filter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kinds = source["kinds"];
	        this.method = source["method"];
	        this.host = source["host"];
	        this.statusMin = source["statusMin"];
	        this.statusMax = source["statusMax"];
	        this.mimeContains = source["mimeContains"];
	        this.process = source["process"];
	        this.pid = source["pid"];
	        this.text = source["text"];
	    }
	}
	export class Summary {
	    id: number;
	    kind: string;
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
	    state: string;
	    hasReqBody: boolean;
	    hasRespBody: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.time = source["time"];
	        this.durationMs = source["durationMs"];
	        this.pid = source["pid"];
	        this.processName = source["processName"];
	        this.clientIp = source["clientIp"];
	        this.remoteAddr = source["remoteAddr"];
	        this.method = source["method"];
	        this.url = source["url"];
	        this.host = source["host"];
	        this.path = source["path"];
	        this.scheme = source["scheme"];
	        this.proto = source["proto"];
	        this.status = source["status"];
	        this.mimeType = source["mimeType"];
	        this.reqSize = source["reqSize"];
	        this.respSize = source["respSize"];
	        this.tlsState = source["tlsState"];
	        this.subMsgCount = source["subMsgCount"];
	        this.note = source["note"];
	        this.color = source["color"];
	        this.error = source["error"];
	        this.state = source["state"];
	        this.hasReqBody = source["hasReqBody"];
	        this.hasRespBody = source["hasRespBody"];
	    }
	}
	export class Page {
	    items: Summary[];
	    total: number;
	    nextCursor: number;
	    hasMore: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Page(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], Summary);
	        this.total = source["total"];
	        this.nextCursor = source["nextCursor"];
	        this.hasMore = source["hasMore"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TLSInfo {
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
	
	    static createFrom(source: any = {}) {
	        return new TLSInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sni = source["sni"];
	        this.alpn = source["alpn"];
	        this.version = source["version"];
	        this.cipher = source["cipher"];
	        this.ja3 = source["ja3"];
	        this.ja3s = source["ja3s"];
	        this.issuer = source["issuer"];
	        this.san = source["san"];
	        this.notAfter = source["notAfter"];
	        this.decryptable = source["decryptable"];
	        this.diagnostic = source["diagnostic"];
	    }
	}
	export class Session {
	    id: number;
	    kind: string;
	    time: number;
	    durationMs: number;
	    pid: number;
	    processName?: string;
	    clientIp?: string;
	    localAddr?: string;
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
	    reqHeaders?: Record<string, Array<string>>;
	    respHeaders?: Record<string, Array<string>>;
	    reqBody?: BlobRef;
	    respBody?: BlobRef;
	    tls?: TLSInfo;
	    subMsgCount?: number;
	    note?: string;
	    color?: string;
	    error?: string;
	    state: string;
	
	    static createFrom(source: any = {}) {
	        return new Session(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.time = source["time"];
	        this.durationMs = source["durationMs"];
	        this.pid = source["pid"];
	        this.processName = source["processName"];
	        this.clientIp = source["clientIp"];
	        this.localAddr = source["localAddr"];
	        this.remoteAddr = source["remoteAddr"];
	        this.method = source["method"];
	        this.url = source["url"];
	        this.host = source["host"];
	        this.path = source["path"];
	        this.scheme = source["scheme"];
	        this.proto = source["proto"];
	        this.status = source["status"];
	        this.mimeType = source["mimeType"];
	        this.reqSize = source["reqSize"];
	        this.respSize = source["respSize"];
	        this.reqHeaders = source["reqHeaders"];
	        this.respHeaders = source["respHeaders"];
	        this.reqBody = this.convertValues(source["reqBody"], BlobRef);
	        this.respBody = this.convertValues(source["respBody"], BlobRef);
	        this.tls = this.convertValues(source["tls"], TLSInfo);
	        this.subMsgCount = source["subMsgCount"];
	        this.note = source["note"];
	        this.color = source["color"];
	        this.error = source["error"];
	        this.state = source["state"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SubMessage {
	    sessionId: number;
	    seq: number;
	    time: number;
	    direction: string;
	    opcode?: number;
	    length: number;
	    body?: BlobRef;
	    preview?: string;
	
	    static createFrom(source: any = {}) {
	        return new SubMessage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.seq = source["seq"];
	        this.time = source["time"];
	        this.direction = source["direction"];
	        this.opcode = source["opcode"];
	        this.length = source["length"];
	        this.body = this.convertValues(source["body"], BlobRef);
	        this.preview = source["preview"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	

}

export namespace store {
	
	export class Stats {
	    sessions: number;
	    subMsgs: number;
	    blobs: number;
	    blobBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new Stats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessions = source["sessions"];
	        this.subMsgs = source["subMsgs"];
	        this.blobs = source["blobs"];
	        this.blobBytes = source["blobBytes"];
	    }
	}

}

