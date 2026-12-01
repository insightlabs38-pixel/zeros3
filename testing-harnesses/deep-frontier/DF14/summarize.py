#!/usr/bin/env python3
"""Render measured DF14 allocation, build, open and lookup receipts."""
import gzip
import json
from pathlib import Path
import sys


COLUMNS = {
    "alloc": ("family", "mode", "profile", "allocated", "packs", "manifests"),
    "build": ("family", "mode", "wire_bytes", "allocated", "heap_growth", "wall_ns", "wchar", "write_bytes",
              "staging_allocated_at_publish", "prior_generation_allocated"),
    "open": ("family", "profile", "elapsed_ns", "cpu_ns", "resident_arrays", "heap_delta", "rss_bytes", "rchar"),
    "lookup": ("family", "profile", "kind", "temperature", "count", "p50_ns", "p95_ns", "cpu_ns",
               "allocated_bytes", "rchar", "read_bytes"),
    "batch": ("family", "profile", "workers", "requested", "elapsed_ns", "cpu_ns", "rchar"),
}
KINDS = {
    "DF14_NATIVE_ALLOC": "alloc",
    "DF14_BUILD_ORDINAL": "build",
    "DF14_BUILD_V2": "build",
    "DF14_BUILD_ORDERED": "build",
    "DF14_OPEN": "open",
    "DF14_LOOKUP": "lookup",
    "DF14_BATCH": "batch",
}


def emit(*items):
    print(*(value if value is not None else "-" for value in items), sep="\t")


def main(names):
    for kind, columns in COLUMNS.items():
        emit("columns", kind, "run", "event", *columns)
    for name in names:
        path = Path(name)
        opener = gzip.open if path.suffix == ".gz" else open
        with opener(path, "rt") as source:
            for line in source:
                event, _, raw = line.partition(" ")
                if event not in KINDS:
                    continue
                row = json.loads(raw)
                if "peak_heap" in row:
                    row["heap_growth"] = row["peak_heap"] - row["heap_start"]
                row.update(row.get("io", {}))
                kind = KINDS[event]
                emit("row", kind, path.name.split(".log")[0], event, *(row.get(key) for key in COLUMNS[kind]))


if __name__ == "__main__":
    main(sys.argv[1:])
