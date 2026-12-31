#!/usr/bin/env python3
# The root of an interval collection from its export alone, written from the rules in section 16zj10 (zeros3.go) without the program:
# header, records with the comments before them, pages cut by FNV-1a 64 of each line, contigs, trailer.
# Usage: verify.py PRESET FILE [TARGET MAXBYTES MAXRECORDS]  -> prints the root and the number of pages
import hashlib, json, sys

preset, path = sys.argv[1], sys.argv[2]
target, maxb, maxr = (int(x) for x in sys.argv[3:6]) if len(sys.argv) > 5 else (64 << 10, 1 << 20, 8192)
meta = b"#"
data = open(path, "rb").read()


def comment(l):
    return not l or l.startswith(meta) or preset == "bed" and (l.startswith(b"track") or l.startswith(b"browser"))


def interval(l):
    f = l.split(b"\t")
    if preset == "bed":
        return f[0], int(f[1]), int(f[2])
    if preset == "gff":
        return f[0], int(f[3]) - 1, int(f[4])
    b = int(f[1]) - 1
    e = b + len(f[3])
    if len(f) > 7:
        for kv in f[7].split(b";"):
            if kv.startswith(b"END="):
                v = kv[4:]
                if v.isdigit() and len(v) <= 15 and int(v) > b:
                    e = int(v)
                break
    return f[0], b, e


def fnv(b):
    h = 14695981039346656037
    for c in b:
        h = ((h ^ c) * 1099511628211) & 0xFFFFFFFFFFFFFFFF
    return h


lines, at = [], 0
while at < len(data):
    j = data.find(b"\n", at)
    e = len(data) if j < 0 else j + 1
    lines.append(data[at:e])
    at = e
header, pending, contigs, pages = b"", b"", [], []
cur = None
started = False
for raw in lines:
    l = raw.rstrip(b"\n").rstrip(b"\r")
    if comment(l):
        if not started:
            header += raw
        else:
            pending += raw
        continue
    started = True
    name, b, e = interval(l)
    if name not in contigs:
        contigs.append(name)
    ci = contigs.index(name)
    if cur is not None and cur["contig"] != ci:
        pages.append(cur)
        cur = None
    if cur is None:
        cur = {"contig": ci, "first": b, "last": b, "max_end": 0, "records": 0, "bytes": 0, "h": hashlib.sha256()}
    rec = pending + raw
    pending = b""
    cur["last"], cur["max_end"], cur["records"], cur["bytes"] = b, max(cur["max_end"], e), cur["records"] + 1, cur["bytes"] + len(rec)
    cur["h"].update(rec)
    if fnv(raw) % target < len(raw) or cur["records"] >= maxr or cur["bytes"] >= maxb:
        pages.append(cur)
        cur = None
if cur is not None:
    pages.append(cur)
layout = {"preset": preset, "meta": "#"}
x = hashlib.sha256()
x.write = x.update
x.write(b"zeros3-intervals 1\n")
x.write(b"layout " + json.dumps(layout, separators=(",", ":")).encode() + b"\n")
x.write(b"header %s %d\n" % (hashlib.sha256(header).hexdigest().encode(), len(header)))
for c in contigs:
    x.write(b"contig %d:%s\n" % (len(c), c))
for p in pages:
    x.write(b"page %d %d %d %d %d %d %s\n" % (p["contig"], p["first"], p["last"], p["max_end"], p["records"], p["bytes"], p["h"].hexdigest().encode()))
x.write(b"trailer %s %d\n" % (hashlib.sha256(pending).hexdigest().encode(), len(pending)))
print(x.hexdigest(), len(pages))
