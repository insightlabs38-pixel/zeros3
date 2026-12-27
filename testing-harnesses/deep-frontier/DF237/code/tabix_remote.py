#!/usr/bin/env python3
# Region reads by htslib (pysam) of a bgzip file and its tabix index, as an S3 client reads them: by presigned URLs and ranges.
# Usage: tabix_remote.py MODE GZ_URL TBI_URL REGIONS_FILE   (MODE: cold = a new reader per region, warm = one reader)
# Prints one JSON line per region: region, lines, sha256 of the lines (each with "\n"), seconds.
import hashlib, json, sys, time
import pysam

mode, gz, tbi, regions = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
url = gz + "##idx##" + tbi
f = pysam.TabixFile(url) if mode == "warm" else None
for r in open(regions).read().split("\n"):
    if not r:
        continue
    t = time.perf_counter()
    g = f or pysam.TabixFile(url)
    try:
        lines = list(g.fetch(region=r))
    except ValueError:  # a contig that the index does not name
        lines = []
    if f is None:
        g.close()
    h = hashlib.sha256()
    for l in lines:
        h.update(l.encode() + b"\n")
    print(json.dumps({"region": r, "lines": len(lines), "sha256": h.hexdigest(), "seconds": time.perf_counter() - t}))
