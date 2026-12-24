#!/usr/bin/env python3
"""soci_model.py PULL_JSONL LAYOUT ARM [SPAN_MIB]: what a SOCI-style lazy pull of the same files would fetch (a model).

SOCI keeps the original blob and digest and puts beside it a zran index (ztoc): checkpoints about every SPAN MiB of
decoded output (default 4), each the compressed offset plus a 32 KiB window, and the file table. A file read fetches
the compressed bytes from the checkpoint before the file to the one after its end (HTTP range on the blob) and
inflates from that checkpoint. Checkpoint offsets are found here by inflating the blob in 4 KiB compressed steps, so
they are accurate to 4 KiB. Printed: per file and in total, compressed bytes fetched, bytes inflated, and the modeled
inflate CPU at the measured compress/gzip rate (145 MB/s, BenchmarkF56Inflate); plus the ztoc size per layer (its
windows gzip -6 compressed, 64 B per checkpoint, the JSON index as the file table).
"""
import bisect, gzip, json, os, sys, zlib

pull, layout, arm = sys.argv[1], sys.argv[2], sys.argv[3]
span = int(float(sys.argv[4]) * (1 << 20)) if len(sys.argv) > 4 else 4 << 20
RATE = 145e6

files = [json.loads(l) for l in open(pull)]
picks = [r for r in files if r["arm"] == arm and r["phase"] == "file"]
index_json = {r["key"]: r["json"] for r in files if r["arm"] == arm and r["phase"] == "index"}
keys = {}
for l in open(os.path.join(layout, "images.jsonl")):
    im = json.loads(l)
    for i, x in enumerate(im["layers"]):
        keys["%s/%s/layer%d" % (im["repo"], im["tag"], i)] = os.path.join(layout, "blobs", "sha256", x["digest"][7:])

cache = {}


def checkpoints(path):
    if path in cache:
        return cache[path]
    blob = open(path, "rb").read()
    d = zlib.decompressobj(16 + zlib.MAX_WBITS)
    pts, out, nxt, win, pos = [(0, 0)], 0, span, b"", 0
    wins = []
    while pos < len(blob):
        chunk = blob[pos:pos + 4096]
        pos += len(chunk)
        o = d.decompress(chunk)
        out += len(o)
        win = (win + o)[-32768:]
        if out >= nxt:
            pts.append((pos, out))
            wins.append(win)
            nxt = out + span
    cache[path] = (pts, len(blob), out, wins)
    return cache[path]


tot_fetch = tot_infl = 0
ztoc = {}
for p in picks:
    path = keys[p["key"]]
    pts, csize, plain, wins = checkpoints(path)
    if p["key"] not in ztoc:
        ztoc[p["key"]] = len(gzip.compress(b"".join(wins))) + 64 * len(pts) + index_json.get(p["key"], 0)
    plains = [q[1] for q in pts]
    a, b = p["offset"], p["offset"] + p["size"]
    i = bisect.bisect_right(plains, a) - 1
    j = bisect.bisect_left(plains, b)
    c0 = pts[i][0]
    c1 = pts[j][0] if j < len(pts) else csize
    fetch, infl = c1 - c0, b - pts[i][1]
    tot_fetch += fetch
    tot_infl += infl
    print("%-50s %-60s size=%9d fetch=%9d inflate=%9d cpu=%.1fms" % (p["key"][-50:], p["name"][-60:], p["size"], fetch, infl, infl / RATE * 1e3))
print("TOTAL files=%d size=%.1fMB fetch=%.1fMB inflate=%.1fMB cpu=%.0fms ztoc=%.2fMB (span %d MiB)" % (
    len(picks), sum(p["size"] for p in picks) / 1e6, tot_fetch / 1e6, tot_infl / 1e6, tot_infl / RATE * 1e3, sum(ztoc.values()) / 1e6, span >> 20))
