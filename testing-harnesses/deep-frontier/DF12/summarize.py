#!/usr/bin/env python3
"""Summarize complete native histories and signed request panels from DF12."""
import collections
import gzip
import json
import math
from pathlib import Path
import sys


def percentile(values, frac):
    return sorted(values)[math.ceil(len(values) * frac) - 1] / 1e6


def unpack(source):
    opener = gzip.open if source.suffix == ".gz" else open
    with opener(source, "rt") as log:
        for line in log:
            key, _, payload = line.partition(" ")
            if key.startswith(("DF8_", "DF9_PACK", "DF12_")) and payload.startswith("{"):
                yield key, json.loads(payload)


def format_row(*fields):
    print(*(value if value != "" else "-" for value in fields), sep="\t")


def main(files):
    format_row("run", "family", "lane", "visible_B", "snapshot_B", "pruned_B", "pack_B",
               "record_count", "pack_index_B", "root_other_alloc_B", "initial_stage_write_B", "placement_write_B",
               "snapshot_prune_write_B", "expiry_write_B", "build_cpu_ms", "lane_peak_above_start_B",
               "warm_4k_p50_ms", "warm_4k_p95_ms", "warm_64k_p50_ms", "warm_whole_p50_ms",
               "warm_mixed_cpu_ms_per_request", "cold_4k_ms", "cold_64k_ms", "cold_whole_ms",
               "cold_4k_records", "cold_64k_records", "cold_whole_records")
    for fil in files:
        path = Path(fil)
        entries = collections.defaultdict(lambda: collections.defaultdict(list))
        for label, row in unpack(path):
            if "family" in row and "lane" in row:
                entries[row["family"], row["lane"]][label].append(row)
        for (family, lane), series in sorted(entries.items()):
            receipt = {x["state"]: x for x in series["DF8_CONTROL_ALLOC"]}
            if "visible" not in receipt:
                continue
            pack = {x["state"]: x for x in series["DF9_PACK"]}.get("visible", {})
            build = next(iter(series["DF8_CONTROL_BUILD"]), {})
            retire = next(iter(series["DF8_RETIRE_IO"]), {})
            heap = next(iter(series["DF12_PEAK"]), {})
            sizes = [receipt.get(state, {}).get("alloc", "") for state in ("visible", "snapshot", "pruned")]
            visible = receipt["visible"]
            warm = [w for w in series["DF8_SIGNED"] if w["state"] == "visible" and w["round"] == 1]
            wr = collections.defaultdict(list)
            for w in warm:
                for k, latencies in w["latency_ns"].items():
                    wr[k].extend(latencies)
            cold = {x["cold_class"]: x for x in series["DF8_SIGNED_COLD"] if x["state"] == "visible"}
            kinds = ("range4", "range64", "whole")
            cold_names = [f"{percentile(cold[k]['latency_ns'][k], .5):.3f}" if k in cold else "" for k in kinds]
            cpu = sum(x["cpu_ns"] for x in warm)
            requests = sum(map(len, wr.values()))
            format_row(path.name.split(".log")[0], family, lane, *sizes, visible["packs"],
                       pack.get("pack_records", ""), pack.get("pack_index_bytes", ""), visible["alloc"] - visible["packs"],
                       build.get("stage_io", {}).get("write_bytes", ""), build.get("placement_io", {}).get("write_bytes", ""),
                       retire.get("prune_under_snapshot", {}).get("write_bytes", ""), retire.get("expire_and_gc", {}).get("write_bytes", ""),
                       f"{build.get('cpu_ns', 0) / 1e6:.2f}", heap.get("heap_peak", 0)-heap.get("heap_start", 0),
                       *[f"{percentile(wr[k], p):.3f}" if wr[k] else "" for k, p in (("range4", .5), ("range4", .95), ("range64", .5), ("whole", .5))],
                       f"{cpu / requests / 1e6:.3f}" if requests else "", *cold_names,
                       *[cold.get(k, {}).get("signed_pack_reads", "") for k in kinds])


if __name__ == "__main__":
    main(sys.argv[1:])
