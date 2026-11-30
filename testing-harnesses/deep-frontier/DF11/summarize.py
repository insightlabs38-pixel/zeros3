#!/usr/bin/env python3
"""Summarize exact served requests and physical allocations."""
import gzip
import json
import math
import sys
from collections import defaultdict
from pathlib import Path


def q(items, fraction):
    return sorted(items)[math.ceil(fraction * len(items)) - 1] / 1e6


def main(files):
    groups = defaultdict(list)
    for name in files:
        path = Path(name)
        opener = gzip.open if path.suffix == ".gz" else open
        count = cold = warm_resident = 0
        with opener(path, "rt") as source:
            for line in source:
                label, _, payload = line.partition(" ")
                if label not in {"DF11_READ", "DF8_CONTROL_ALLOC"}:
                    continue
                r = json.loads(payload)
                if label == "DF8_CONTROL_ALLOC":
                    print("allocation",path,r["family"],r["lane"],r["alloc"],sep="\t")
                    continue
                count += r["requests"]
                if "evict" in r:
                    cold += 1
                    warm_resident += r["evict"]["WarmAfter"]
                groups[r["family"],r["lane"],r["temp"],r["class"]].append(r)
        print("run", path, count, cold, warm_resident, sep="\t")
    print("family\tlane\ttemp\tseries\tclass\tn\tp50_ms\tp95_ms\tcpu_ms_per_request\tplain_bytes_per_request")
    for key, rows in sorted(groups.items()):
        n = sum(r["requests"] for r in rows)
        cpu = sum(r["process_cpu_ns"] for r in rows) / n / 1e6
        plain = sum(r["codec"]["PlainBytes"] for r in rows) // n
        for kind in sorted(rows[0]["complete_ns"]):
            samples = [ns for r in rows for ns in r["complete_ns"][kind]]
            print(*key,kind,len(samples),f"{q(samples,.5):.3f}",f"{q(samples,.95):.3f}",f"{cpu:.3f}",plain,sep="\t")


if __name__ == "__main__":
    main(sys.argv[1:])
