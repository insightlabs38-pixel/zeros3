"""Flatten DF4 raw service receipts without pooling unlike request classes."""

import argparse
import csv
import gzip
import json
import pathlib
import sys


CLASSES = ("whole", "range4", "range64", "head", "put")


def percentile(samples, percent):
    if not samples:
        return ""
    return sorted(samples)[(len(samples) * percent + 99) // 100 - 1]


def tables(path):
    family = "unknown"
    read = gzip.open if path.suffix == ".gz" else open
    with read(path, "rt", encoding="utf-8") as receipt:
        for line in receipt:
            prefix, _, body = line.partition(" ")
            if prefix == "DF3OPT":
                family = json.loads(body)["family"]
            if prefix == "DF4SERVICE":
                yield family, json.loads(body)


def rows(paths):
    for path in paths:
        for family, data in tables(path):
            samples = data["samples_ns"]
            phases = {
                "file": path.name,
                "family": family,
                "mode": data["mode"],
                "phase": data["phase"],
                "round": data["round"],
                "clients": data["clients"],
                "requested": data["requested"],
                "failures_all": sum(data["failures"].values()),
                "cpu_ns_all": data["cpu_ns"],
                "wall_ns_all": data["wall_ns"],
                "allocated_bytes_all": data["alloc_bytes"],
                "heap_peak_sampled_bytes": data.get("heap_peak_sampled_bytes", ""),
                "gc_cycles_all": data["gc_cycles"],
                "write_bytes_all": data["io"].get("write_bytes", ""),
                "maintenance_wall_ns": (data["maintenance"] or {}).get("wall_ns", ""),
                "maintenance_error": (data["maintenance"] or {}).get("error", ""),
            }
            if sum(map(len, samples.values())) != data["requested"]:
                raise ValueError(f'incomplete request evidence in {path} {data["mode"]} {data["phase"]}')
            for kind in CLASSES:
                if kind not in samples:
                    continue
                yield phases | {
                    "request_class": kind,
                    "samples": len(samples[kind]),
                    "p50_ns": percentile(samples[kind], 50),
                    "p95_ns": percentile(samples[kind], 95),
                    "p99_ns": percentile(samples[kind], 99),
                    "first_byte_p99_ns": percentile(data.get("first_byte_ns", {}).get(kind), 99),
                    "dispatch_p99_ns": percentile(data.get("dispatch_ns", {}).get(kind), 99),
                    "offered_e2e_p99_ns": percentile(data.get("offered_end_to_end_ns", {}).get(kind), 99),
                }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("receipts", type=pathlib.Path, nargs="+")
    args = parser.parse_args()
    records = iter(rows(args.receipts))
    try:
        first = next(records)
    except StopIteration as error:
        parser.error(f"no service receipts ({error!r})")
    writer = csv.DictWriter(sys.stdout, fieldnames=first)
    writer.writeheader()
    writer.writerow(first)
    writer.writerows(records)


if __name__ == "__main__":
    main()
