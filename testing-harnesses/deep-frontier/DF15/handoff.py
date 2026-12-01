#!/usr/bin/env python3
"""DF16 handoff reference: conditional cost of each version given all
earlier versions under one long-window LZMA stream (dictionary 64 MiB,
preset 6). This bounds what shared cross-record context could reach with
a strong codec; it is not a ZeroS3 representation."""
import json, lzma, sys, time
from pathlib import Path


def xz(b):
    f = [{"id": lzma.FILTER_LZMA2, "preset": 6, "dict_size": 64 << 20}]
    return len(lzma.compress(b, format=lzma.FORMAT_RAW, filters=f))


def main():
    root = Path(sys.argv[1])
    for fam, names in json.loads(sys.argv[2]).items():
        data = [(root / n).read_bytes() for n in names]
        t = time.process_time()
        prev, acc, row = 0, b"", {"family": fam, "alone": [], "conditional": []}
        for d in data:
            acc += d
            now = xz(acc)
            row["conditional"].append(now - prev)
            row["alone"].append(xz(d))
            prev = now
        row["cpu_s"] = round(time.process_time() - t, 1)
        print(json.dumps(row), flush=True)


if __name__ == "__main__":
    main()
