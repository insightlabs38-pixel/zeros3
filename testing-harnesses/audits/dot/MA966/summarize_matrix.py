#!/usr/bin/env python3
"""Summarize ZIP range counts from the native MA954/956/958 harnesses.

Pass the completed matrix.log, not a partial process transcript. Segment
canonical bytes represent logical requests; pack bytes are returned by local
file ReadAt calls. Neither measures physical block-device traffic.
"""
import argparse
import re
import statistics
from pathlib import Path


def parse(path, experiment):
    groups = {}
    pattern = re.compile(r"\b" + experiment + r" target=(\d+)\b")
    numeric = ("target", "round", "arm", "bytes", "calls", "cpu", "wall",
               "B", "N", "packedBytes", "packedCalls")
    log = path.read_text(encoding="utf-8")
    if "\nPASS\n" not in log:
        raise ValueError("the test did not report a terminal PASS")
    for line in log.splitlines():
        match = pattern.search(line)
        if not match:
            continue
        row = dict(re.findall(r"(\w+)=([^ ]+)", line[match.start():]))
        row = {key: int(value) if key in numeric else value
               for key, value in row.items()}
        if not set(numeric).issubset(row) or "lane" not in row:
            raise ValueError(f"incomplete row: {line}")
        bucket = groups.setdefault((row["target"], row["lane"]), {})
        by_arm = bucket.setdefault(row["round"], {})
        if row["arm"] in by_arm:
            raise ValueError(f"duplicate round/arm: {line}")
        by_arm[row["arm"]] = row
    if not groups:
        raise ValueError(f"no completed rows for {experiment}")
    return groups


def summarize(groups, candidate, baseline, metrics, rounds):
    print("target\tlane\tmetric\tbase_median\tcandidate_median\t"
          "median_paired_ratio\tpaired_n\tzero_baseline_pairs"
          "\tidentical_pairs")
    for (target, lane), pairs in sorted(groups.items()):
        if set(pairs) != set(range(rounds)):
            raise ValueError(f"missing/unexpected round: {target}/{lane}")
        if any(candidate not in arms or baseline not in arms
               for arms in pairs.values()):
            raise ValueError(f"missing arm: {target}/{lane}")
        for metric in metrics:
            b, c = zip(*[(v[baseline][metric], v[candidate][metric])
                         for _, v in sorted(pairs.items())])
            if metric in {"cpu", "wall"}:
                # Linux process CPU samples can have zero resolution for fast reads.
                usable = [y / x for x, y in zip(b, c) if x > 0 and y > 0]
            else:
                usable = [y / x for x, y in zip(b, c) if x > 0]
            ratio = f"{statistics.median(usable):.6f}" if usable else "NA"
            print(target, lane, metric, statistics.median(b),
                  statistics.median(c), ratio, len(usable), b.count(0),
                  sum(x == y for x, y in zip(b, c)), sep="\t")


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("log", type=Path)
    p.add_argument("experiment", choices=("MA954", "MA956", "MA958", "MA966"))
    p.add_argument("--candidate", type=int, default=2)
    p.add_argument("--baseline", type=int, default=0)
    p.add_argument("--rounds", type=int, default=5)
    a = p.parse_args()
    if a.candidate == a.baseline or a.rounds < 1:
        p.error("different arms and at least one round are required")
    summarize(parse(a.log, a.experiment), a.candidate, a.baseline,
              ("bytes", "calls", "packedBytes", "packedCalls",
               "B", "N", "wall", "cpu"), a.rounds)

