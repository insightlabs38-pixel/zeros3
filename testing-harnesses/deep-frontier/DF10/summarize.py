#!/usr/bin/env python3
"""Read the native DF10 receipts and pool samples by measurement regime."""
import argparse
from collections import defaultdict
import gzip
import json
import math
from pathlib import Path


def p(values, fraction):
    return sorted(values)[math.ceil(len(values) * fraction) - 1]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("files", type=Path, nargs="+")
    options = parser.parse_args()
    groups = defaultdict(list)
    for path in options.files:
        opener = gzip.open if path.suffix == ".gz" else open
        count, cold, resident = 0, 0, 0
        with opener(path, "rt") as stream:
            for line in stream:
                label, _, payload = line.partition(" ")
                if label == "DF8_CONTROL_ALLOC":
                    row = json.loads(payload)
                    print("allocation", path, row["family"], row["alloc"], row["packs"], sep="\t")
                if label not in {"DF10_CONFIRM", "DF10_SCHEDULE"}:
                    continue
                row = json.loads(payload)
                count += row["requests"]
                if "eviction" in row:
                    cold += 1
                    resident += row["eviction"]["WarmAfter"]
                groups[(row["family"], row["mode"], row.get("regime", "warm"), row["class"])].append(row)
        print("run",path,"exact_requests",count,"cold",cold,"resident_after_eviction",resident,sep="\t")
    print("family\tmode\tregime\tseries\tclass\tn\tfirst_p50_ms\tfirst_p95_ms\tcomplete_p50_ms\tcomplete_p95_ms"
          "\tmean_cpu_ms_per_request_for_series\tmean_plain_bytes_per_request_for_series"
          "\tmean_os_read_bytes_per_request_for_series")
    for key, rows in sorted(groups.items()):
        n = sum(r["requests"] for r in rows)
        mean_cpu = sum(r["process_cpu_ns"] for r in rows) / n / 1e6
        plain = sum(r["codec"]["PlainBytes"] for r in rows) // n
        physical = sum(r["io"].get("read_bytes", 0) for r in rows) // n
        for kind in sorted(rows[0]["first_ns"]):
            first = [value for r in rows for value in r["first_ns"][kind]]
            complete = [value for r in rows for value in r["complete_ns"][kind]]
            summary = [f"{p(v,f)/1e6:.3f}" for v in (first,complete) for f in (.5,.95)]
            print(*key,kind,len(first),*summary,f"{mean_cpu:.3f}",plain,physical,sep="\t")


if __name__ == "__main__":
    main()
