#!/usr/bin/env python3
"""Condense DF13 native receipts without mixing physical and modeled prices."""
from collections import defaultdict
import gzip
import json
from pathlib import Path
import statistics
import sys


def rows(path):
    opener = gzip.open if path.suffix == ".gz" else open
    with opener(path, "rt") as log:
        for line in log:
            key, _, data = line.partition(" ")
            if key.startswith(("DF8_", "DF13_")) and data.startswith("{"):
                yield key, json.loads(data)


def emit(*items):
    print(*(v if v is not None and v != "" else "-" for v in items), sep="\t")


def main(filenames):
    emit("run", "family", "lane", "visible_B", "snapshot_B", "pruned_B", "pack_B",
         "candidates_encoded", "preverified", "planner_cpu_ms", "materialized_B", "base_exposure_B",
         "rank_query_ms", "postings", "membership_probes", "certified", "index_memory_model_B",
         "persistent_file_B", "live_heap_MiB", "plan_model_B", "plan_projected_layout_B",
         "candidate_and_stage_write_B", "placement_write_B",
         "prune_write_B", "expiry_write_B", "warm_4KiB_ms", "warm_64KiB_ms", "warm_whole_ms")
    for filename in filenames:
        path = Path(filename)
        arms = defaultdict(lambda: defaultdict(list))
        for key, value in rows(path):
            if "family" in value and "lane" in value:
                arms[value["family"], value["lane"]][key].append(value)
        for (family, lane), arm in sorted(arms.items()):
            if not arm["DF13_GRAPH"]:
                continue
            physical = {x["state"]: x for x in arm["DF8_CONTROL_ALLOC"]}
            phase = next(iter(arm["DF8_CONTROL_BUILD"]), {})
            retired = next(iter(arm["DF8_RETIRE_IO"]), {})
            native = arm["DF13_GRAPH"][0]
            report = native["report"]
            discovery = report["discovery"]
            local = arm["DF13_SEARCH"]
            index = next(iter(arm["DF13_INDEX"]), {})
            persisted = next(iter(arm["DF13_PERSISTENT"]), {})
            warmed = [x for x in arm["DF8_SIGNED"] if x["state"] == "visible" and x["round"] == 1]
            def median(key):
                return round(statistics.median([v for x in warmed for v in x["latency_ns"][key]]) / 1e6, 3) if warmed else None
            def work(io, stage):
                return io.get(stage, {}).get("write_bytes")
            emit(path.name.split(".log")[0], family, lane,
                 *(physical.get(s, {}).get("alloc") for s in ("visible", "snapshot", "pruned")),
                 physical.get("visible", {}).get("packs"), report["encodes"], discovery["verified_matches"],
                 round(native["cpu_ns"] / 1e6, 3), native["source_loaded_bytes"], native["base_exposure_bytes"],
                 round((sum(q["query_ns"] for q in local) / 1e6 if local else discovery["rank_seconds"] * 1000), 3),
                 sum(q["postings"] for q in local) if local else None,
                 sum(q["probes"] for q in local) if local else None,
                 sum(q["certified"] for q in local) if local else None, index.get("payload_estimate", discovery.get("index_bytes")),
                 persisted.get("committed_index_bytes"), report.get("heap_mib"), report["planned"]["bytes"],
                 report["planned"].get("layout_allocated_bytes"),
                 work(phase, "stage_io"), work(phase, "placement_io"),
                 work(retired, "prune_under_snapshot"), work(retired, "expire_and_gc"),
                 *(median(k) for k in ("range4", "range64", "whole")))


if __name__ == "__main__":
    main(sys.argv[1:])
