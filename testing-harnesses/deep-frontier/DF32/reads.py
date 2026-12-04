#!/usr/bin/env python3
"""DF32: signed S3 read check of an optimized store against the ingest-time digests.

usage: reads.py BINARY STORE SUMS.json
Serves STORE with DF28 s3lane's local server (fixed local test keys, loopback only) and GETs every key, whole and
one 64 KiB range per object of 1 MiB or more, comparing SHA-256 with SUMS (from ingest.py). Prints one JSON row.
"""
import hashlib, json, random, sys, time
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "DF28"))
import s3lane  # noqa: E402


def main():
    binary, store, sums = sys.argv[1], Path(sys.argv[2]), json.loads(Path(sys.argv[3]).read_text())
    rng = random.Random(32032)
    whole = ranges = 0
    t0 = time.perf_counter()
    with open(store.parent / "reads.log", "ab") as log, s3lane.Server("zeros3", binary, store, log):
        s3 = s3lane.client(2)
        for k in sorted(sums):
            b = s3.get_object(Bucket=s3lane.BUCKET, Key=k)["Body"].read()
            if hashlib.sha256(b).hexdigest() != sums[k]:
                raise SystemExit(f"{k}: whole read not exact")
            whole += 1
            if len(b) >= 1 << 20:
                off = rng.randrange(0, len(b) - 65536)
                r = s3.get_object(Bucket=s3lane.BUCKET, Key=k, Range=f"bytes={off}-{off + 65535}")["Body"].read()
                if r != b[off:off + 65536]:
                    raise SystemExit(f"{k}@{off}: range read not exact")
                ranges += 1
    print(json.dumps({"reads_ok": True, "whole": whole, "ranges": ranges, "seconds": round(time.perf_counter() - t0, 2)}))


if __name__ == "__main__":
    main()
