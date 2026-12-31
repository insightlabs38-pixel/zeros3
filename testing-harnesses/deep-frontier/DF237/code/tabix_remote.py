#!/usr/bin/env python3
# Region reads by htslib (pysam) of a bgzip file and its tabix index, as an S3 client reads them: by presigned URLs and ranges.
# Usage: tabix_remote.py MODE GZ_URL TBI_URL REGIONS_FILE   (MODE: cold = a new reader per region, warm = one reader)
# Prints one JSON line per region: region, lines, sha256 of the lines (each with "\n"), seconds.
import hashlib, json, os, sys, tempfile, time
import pysam

# htslib keeps a downloaded index in the working directory under its base name: work in an empty one, and in cold mode empty it
# after each region, so that every cold read fetches the index again.
os.chdir(tempfile.mkdtemp())

mode, gz, tbi, regions = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
f = pysam.TabixFile(gz, index=tbi) if mode == "warm" else None
for r in open(regions).read().split("\n"):
    if not r:
        continue
    t = time.perf_counter()
    g = f or pysam.TabixFile(gz, index=tbi)
    try:
        lines = list(g.fetch(region=r))
    except ValueError:  # a contig that the index does not name
        lines = []
    if f is None:
        g.close()
        for x in os.listdir("."):
            os.remove(x)
    h = hashlib.sha256()
    for l in lines:
        h.update(l.encode() + b"\n")
    print(json.dumps({"region": r, "lines": len(lines), "sha256": h.hexdigest(), "seconds": time.perf_counter() - t}))
