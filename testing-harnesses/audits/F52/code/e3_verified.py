"""Bytes a range read makes the server decode and verify: every chunk that overlaps the range is read whole and its
SHA-256 checked. From chunk ends (lab dump, engine chunker) and recorded request traces."""
import json, sys, glob, os, bisect, collections
ends = {}
for l in open(sys.argv[1]):
    d = json.loads(l); ends[(d["mode"], os.path.basename(d["file"]))] = d["ends"]
def touched(e, s, t):  # [s, t] inclusive
    i = bisect.bisect_right(e, s); j = bisect.bisect_left(e, t + 1)
    lo = e[i - 1] if i > 0 else 0
    hi = e[min(j, len(e) - 1)]
    return hi - lo, j - i + 1
print(f"{'trace':34s} {'wire':>11s} " + " ".join(f"{m+' verified':>14s} {m+' chunks':>10s}" for m in ("cdc", "pagecut")))
for tr in sorted(glob.glob(sys.argv[2])):
    L = [json.loads(l) for l in open(tr) if '"GET"' in l and '"r"' in l]
    wire = sum(x["b"] for x in L)
    cells = []
    for m in ("cdc", "pagecut"):
        vb = nc = 0
        for x in L:
            s, t = map(int, x["r"].split("=")[1].split("-"))
            b, n = touched(ends[(m, os.path.basename(x["p"]))], s, t); vb += b; nc += n
        cells.append(f"{vb:14d} {nc:10d}")
    print(f"{os.path.basename(tr):34s} {wire:11d} " + " ".join(cells))
