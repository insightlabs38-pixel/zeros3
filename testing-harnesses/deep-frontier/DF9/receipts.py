#!/usr/bin/env python3
"""Summarize complete native allocations and compare two recorded lane orders."""
import argparse
from collections import defaultdict
import gzip
import json
import math
import pathlib


def read(path):
    sources = {"alloc": {}, "alias": {}, "reads": defaultdict(list), "fallback": []}
    opener = gzip.open if path.suffix == ".gz" else open
    with opener(path, "rt") as stream:
        for line in stream:
            label, _, rest = line.partition(" ")
            if label not in {"DF8_CONTROL_ALLOC", "DF9_NATIVE_ALIAS",
                              "DF8_SIGNED", "DF8_SIGNED_COLD", "DF9_REFUSAL"}:
                continue
            row = json.loads(rest)
            if label == "DF8_CONTROL_ALLOC":
                key = (row["family"], row["lane"], row["state"])
                sources["alloc"][key] = row["alloc"]
            elif label == "DF9_NATIVE_ALIAS":
                sources["alias"][(row["family"], row["lane"])] = row["same_selection_as"]
            elif label == "DF9_REFUSAL":
                sources["fallback"].append(row)
            else:
                for kind, samples in row["latency_ns"].items():
                    temperature = "cold" if label.endswith("_COLD") else f"round{row['round']}"
                    key = (row["family"], row["lane"], row["state"], temperature, kind)
                    sources["reads"][key].extend(samples)
    for (family, lane), original in sources["alias"].items():
        for state in ("visible", "snapshot", "pruned"):
            key = (family, original, state)
            if key in sources["alloc"]:
                sources["alloc"][(family, lane, state)] = sources["alloc"][key]
    return sources


def percentile(values, fraction):
    return values[math.ceil(fraction * len(values)) - 1]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("logs", type=pathlib.Path, nargs="+")
    parser.add_argument("--reads", action="store_true")
    options = parser.parse_args()
    all_results = [read(path) for path in options.logs]
    totals = all_results[0]["alloc"]
    print("family\tlane\tvisible\tsnapshot\tpruned")
    for family, lane in sorted({key[:2] for key in totals}):
        states = [totals.get((family, lane, state), "-") for state in ("visible", "snapshot", "pruned")]
        print(family, lane, *states, sep="\t")
    for path, result in zip(options.logs[1:], all_results[1:]):
        other = result["alloc"]
        both = totals.keys() & other.keys()
        differences = [(key, totals[key], other[key]) for key in sorted(both) if totals[key] != other[key]]
        print(f"{path}\tmatched={len(both) - len(differences)}\tdifferent={len(differences)}"
              f"\tfirst_only={len(totals.keys() - other.keys())}\trepeat_only={len(other.keys() - totals.keys())}")
        for key, first, repeat in differences:
            print(*key, first, repeat, repeat - first, sep="\t")
    for path, result in zip(options.logs, all_results):
        count = sum(len(samples) for samples in result["reads"].values())
        print(f"{path}\texact_signed_observations={count}\trefusal_receipts={len(result['fallback'])}")
    if options.reads:
        print("family\tlane\tstate\tregime\tread\tn\tp50_ns\tp95_ns")
        pooled = defaultdict(list)
        for result in all_results:
            aliases = result["alias"]
            lane_names = defaultdict(list)
            for (family, lane), target in aliases.items():
                lane_names[(family, target)].append(lane)
            for (family, lane, state, regime, kind), samples in result["reads"].items():
                for name in [lane] + lane_names[(family, lane)]:
                    pooled[family, name, state, regime, kind].extend(samples)
        for key, values in sorted(pooled.items()):
            ordered = sorted(values)
            print(*key, len(ordered), percentile(ordered, 0.5), percentile(ordered, 0.95), sep="\t")


if __name__ == "__main__":
    main()
