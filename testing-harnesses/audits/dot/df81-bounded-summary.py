#!/usr/bin/env python3
"""Pair and summarize published DF81 offload and similarity audit receipts.

Pass the checked-out testing-harnesses/audits/dot directory, or run in it.
Read-only; requires Python stdlib. Timings and memory claims remain restricted
to the timed interval and environment printed in each experiment's README.
"""
from collections import defaultdict
from pathlib import Path
import re
import statistics
import sys

root = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
fields = re.compile(r"(\w+)=(-?\w+)")

def lanes(batch, name, expected, classifier=("lane",), exact=()):
    path = root / batch / "raw" / name
    rows = defaultdict(lambda: defaultdict(dict))
    for line in path.read_text().splitlines():
        if f" {batch.upper()} row " not in line:
            continue
        item = dict(fields.findall(line))
        lane = tuple(item[k] for k in classifier)
        rep, mode = int(item["rep"]), int(item["mode"])
        assert mode not in rows[lane][rep], (batch, lane, rep, mode, "duplicate")
        rows[lane][rep][mode] = item
    assert rows, batch
    for lane, reps in sorted(rows.items()):
        assert set(reps) == set(range(expected[lane[0]])), (batch, lane, reps.keys())
        assert all(set(m) == set(expected["modes"]) for m in reps.values()), (batch, lane, "missing arms")
        for k in exact:
            assert len({m[k] for p in reps.values() for m in p.values()}) == 1, (batch, lane, k)
        yield "/".join(lane), list(reps.values())

def med(rows, mode, key):
    return statistics.median(int(r[mode][key]) for r in rows)

def paired_ratio(rows, baseline, trial, key):
    return statistics.median(int(r[trial][key])/int(r[baseline][key]) for r in rows)

def paired_diff(rows, baseline, trial, key):
    return statistics.median(int(r[trial][key])-int(r[baseline][key]) for r in rows)

def offload_bytes(batch, baseline, trial, modes):
    cases={"nginx":5, "zstd":5, "curl":3, "modes":modes}
    print(batch, "logical local reads, independent origin bytes unchanged")
    for lane, rows in lanes(batch, "native.log", cases, exact=("verified", "get_bytes")):
        print(lane, f"{med(rows,baseline,'local_bytes'):,.0f} → {med(rows,trial,'local_bytes'):,.0f}",
              f"alloc ratio {paired_ratio(rows,baseline,trial,'alloc'):.3f}")

offload_bytes("ma2241", 2, 3, (0,1,2,3))
offload_bytes("ma2243", 3, 4, (3,4))
print("ma2246 isolated builder")
for lane, rows in lanes("ma2246", "native.log", {"nginx":7,"zstd":7,"lzrc":7,"modes":(0,1)}, exact=("output",)):
    print(lane, f"alloc ratio {paired_ratio(rows,0,1,'alloc'):.3f}",
          f"CPU ratio {paired_ratio(rows,0,1,'cpu'):.3f}")
print("ma2247 forced-GC checkpoint live heap, not peak")
for lane, rows in lanes("ma2247","native.log",{"zstd":3,"curl":3,"modes":(2,3,5)}, exact=("verified", "get_bytes")):
    for key in ("live_after_put_max", "live_after_verify_max"):
        print(lane, key, "threshold", f"{paired_diff(rows,2,3,key):+,}",
              "retention control", f"{paired_diff(rows,3,5,key):+,}")
print("ma2249 file-backed extractor CPU")
for lane, rows in lanes("ma2249","focus.log",{"nginx":5,"zstd":5,"curl":5,"modes":(0,1)}, ("lane","dual"), ("digest",)):
    print(lane, f"{paired_ratio(rows,0,1,'cpu'):.3f}")
