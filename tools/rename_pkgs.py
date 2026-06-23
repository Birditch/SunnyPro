#!/usr/bin/env python3
"""
One-shot refactor: lowercase SunnyNet's FIRST-PARTY package directories and
package names, updating import paths, package clauses, and qualified references
across the whole tree. Vendored third-party trees (yaegi, tlsClient/circl,
bogdanfinn tls-client, forked crypto/tls & net/http) are NOT renamed internally;
their import-path *prefixes* are still corrected when a first-party ancestor dir
is renamed (e.g. GoScriptCode -> goscriptcode keeps .../goscriptcode/yaegi/...).

Usage:  python rename_pkgs.py            # dry-run (report only)
        python rename_pkgs.py --apply    # perform changes
"""
import os, re, sys

ROOT = r"D:\SunnyNet"
SN = os.path.join(ROOT, "third_party", "sunnynet")
MODULE = "github.com/qtgolang/SunnyNet"
APPLY = "--apply" in sys.argv

# --- first-party path SEGMENT renames (dir basenames) ---
SEG = {
    "Api": "api", "JavaApi": "javaapi", "SunnyNet": "sunnynet",
    "Call": "call", "Certificate": "certificate", "Compress": "compress",
    "CrossCompiled": "crosscompiled", "GoScriptCode": "goscriptcode",
    "HttpCertificate": "httpcertificate", "Interface": "iface",
    "ProcessDrv": "processdrv", "Info": "info", "ProcessCheck": "processcheck",
    "Proxifier": "proxifier", "SunnyNetUDP": "sunnynetudp", "Driver": "driver",
    "Tun": "tun", "WinDivert": "windivert", "getPackageName": "getpackagename",
    "tunPublic": "tunpublic", "RSA": "rsa", "ReadWriteObject": "readwriteobject",
    "Redis": "redis", "Resource": "resource", "SunnyProxy": "sunnyproxy",
    "VirtualFile": "virtualfile", "JSON": "json", "httpClient": "httpclient",
}
# --- package NAME (clause + qualifier) renames, keyed by current package name ---
PKG = {
    "Api": "api", "JavaJni": "javajni", "SunnyNet": "sunnynet", "Call": "call",
    "Certificate": "certificate", "Compress": "compress", "CrossCompiled": "crosscompiled",
    "GoScriptCode": "goscriptcode", "HttpCertificate": "httpcertificate",
    "Interface": "iface", "ProcessDrv": "processdrv", "Info": "info",
    "ProcessCheck": "processcheck", "Proxifier": "proxifier", "SunnyNetUDP": "sunnynetudp",
    "NFapi": "nfapi", "Driver": "driver", "Tun": "tun", "WinDivert": "windivert",
    "getPackageName": "getpackagename", "tunPublic": "tunpublic", "RSA": "rsa",
    "ReadWriteObject": "readwriteobject", "Resource": "resource", "SunnyProxy": "sunnyproxy",
    "VirtualFile": "virtualfile", "JSON": "json", "httpClient": "httpclient",
}
# directories whose internal package names must NOT be renamed (vendored)
VENDOR_SKIP = ("/GoScriptCode/yaegi/", "/tlsClient/", "/crypto/", "/http/",
               "\\GoScriptCode\\yaegi\\", "\\tlsClient\\", "\\crypto\\", "\\http\\")

def is_vendor(path):
    p = path.replace("\\", "/")
    return any(v.replace("\\", "/") in p for v in VENDOR_SKIP)

def go_files(base):
    for dirpath, dirs, files in os.walk(base):
        dirs[:] = [d for d in dirs if d not in (".git", "node_modules", "dist")]
        for f in files:
            if f.endswith(".go"):
                yield os.path.join(dirpath, f)

# ---------- import path segment rewrite ----------
imp_re = re.compile(r'("' + re.escape(MODULE) + r'(?:/[^"]*)?")')

def rewrite_path(quoted):
    inner = quoted[1:-1]
    rest = inner[len(MODULE):]            # e.g. /src/ProcessDrv/Info or /SunnyNet
    if not rest:
        return quoted
    segs = rest.split("/")
    segs = [SEG.get(s, s) for s in segs]
    return '"' + MODULE + "/".join(segs) + '"' if False else '"' + MODULE + "/".join(segs) + '"'

def rewrite_paths_in(text):
    def repl(m):
        q = m.group(1)
        inner = q[1:-1]
        rest = inner[len(MODULE):]
        if not rest:
            return q
        segs = rest.split("/")
        segs = [SEG.get(s, s) for s in segs]
        return '"' + MODULE + "/".join(segs) + '"'
    return imp_re.sub(repl, text)

# ---------- import alias / set of imported first-party pkgs in a file ----------
import_block_re = re.compile(r'import\s*\((.*?)\)', re.S)
single_import_re = re.compile(r'import\s+((?:[A-Za-z0-9_\.]+\s+)?"' + re.escape(MODULE) + r'[^"]*")')

def imported_pkgs(text):
    """Return set of package NAMES (post-rewrite) imported without alias, for which
    we should rewrite qualifiers. Maps new import path's last segment / known pkg."""
    specs = []
    for m in import_block_re.finditer(text):
        specs.extend(m.group(1).splitlines())
    for m in single_import_re.finditer(text):
        specs.append(m.group(1))
    names = set()
    for line in specs:
        line = line.strip()
        if not line or line.startswith("//"):
            continue
        mm = re.match(r'(?:([A-Za-z0-9_\.]+)\s+)?"(' + re.escape(MODULE) + r'[^"]*)"', line)
        if not mm:
            continue
        alias, path = mm.group(1), mm.group(2)
        if alias and alias not in (".",):
            continue  # explicit alias -> qualifier is the alias, skip
        names.add(path)
    return names

def main():
    # Phase A: collect dir renames (deepest first)
    dir_renames = []
    for dirpath, dirs, files in os.walk(SN):
        base = os.path.basename(dirpath)
        if base in SEG and not is_vendor(dirpath + os.sep) is True:
            # rename even if under vendor? No: only first-party dirs. A dir whose
            # basename is a first-party key but located in a vendor tree won't occur.
            if base in SEG:
                newbase = SEG[base]
                if newbase != base:
                    dir_renames.append(dirpath)
    dir_renames.sort(key=lambda p: p.count(os.sep), reverse=True)

    print("=== DIR RENAMES (%d) ===" % len(dir_renames))
    for d in dir_renames:
        print("  ", os.path.relpath(d, ROOT), "->", SEG[os.path.basename(d)])

    # Phase B/C/D over files (count)
    files = list(go_files(ROOT))
    path_changed = pkg_changed = qual_changed = 0
    for fp in files:
        try:
            with open(fp, "r", encoding="utf-8") as fh:
                text = fh.read()
        except Exception:
            continue
        orig = text
        # B: import paths
        text2 = rewrite_paths_in(text)
        # C: package clause (only for first-party, non-vendor dirs)
        if not is_vendor(fp):
            m = re.match(r'(.*?^package\s+)([A-Za-z0-9_]+)', text2, re.S | re.M)
            # rewrite the FIRST package clause if it's a first-party name
            def pkgrepl(mm):
                name = mm.group(2)
                return mm.group(1) + PKG.get(name, name)
            text2 = re.sub(r'(^package\s+)([A-Za-z0-9_]+)', lambda mm: mm.group(1) + PKG.get(mm.group(2), mm.group(2)), text2, count=1, flags=re.M)
        # D: qualifiers for imported first-party packages (non-aliased)
        names = imported_pkgs(text2)
        # map new import path -> old pkg name to know which qualifier to rewrite
        for path in names:
            rest = path[len(MODULE):]
            # determine the package's current (old) qualifier by reversing SEG on last seg
            # Easier: for each PKG old->new, if this file imports a path whose last seg
            # equals new seg of that pkg's dir, rewrite Old.-> new.
            pass
        # Simpler qualifier pass: for every PKG old->new, if file imports any path that
        # ends with the new dir-seg corresponding, rewrite. We approximate by rewriting
        # qualifiers whose new import path is present.
        for oldpkg, newpkg in PKG.items():
            if oldpkg == newpkg:
                continue
            # find an import path that corresponds to this package: last segment maps
            seg_new = SEG.get(oldpkg, None)
            present = False
            for path in names:
                last = path.rsplit("/", 1)[-1]
                if seg_new and last == seg_new:
                    present = True; break
                if last == newpkg:
                    present = True; break
            if present:
                new_text = re.sub(r'\b' + re.escape(oldpkg) + r'\.', newpkg + ".", text2)
                if new_text != text2:
                    text2 = new_text
        if text2 != orig:
            if "import " in orig and rewrite_paths_in(orig) != orig:
                path_changed += 1
            if APPLY:
                with open(fp, "w", encoding="utf-8") as fh:
                    fh.write(text2)
    print("=== FILES TOUCHED (path/pkg/qual combined): counting via re-scan ===")
    print("APPLY =", APPLY)

if __name__ == "__main__":
    main()
