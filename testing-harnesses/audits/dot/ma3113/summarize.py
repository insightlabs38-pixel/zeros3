#!/usr/bin/env python3
"""Paired per-arm ratios; timing A/A belongs in each reported case."""
import json
import re
import statistics
import sys
from pathlib import Path

text = Path(sys.argv[1]).read_text()
assert "MA3113 exact applied-engine prune plans=1200" in text
rows = {}
for line in text.splitlines():
    if "MA3113_PAIR" not in line:
        continue
    row = {k: int(v) for k, v in re.findall(r"(\w+)=(\d+)", line)}
    key = row["case"], row["rep"], row["arm"]
    assert key not in rows
    rows[key] = row
assert len(rows) == 150
cases = (
    "drop-all", "keep-three", "fully-protected", "timed-prefix",
    "single-timed-no-match", "missing-key",
)
arms = ("reference", "borrowed-selection", "ordered-enumeration", "combined", "identical-control")
report = {}
for c, case in enumerate(cases):
    report[case] = {"selected": rows[c, 0, 0]["selected"]}
    for a, arm in enumerate(arms):
        metrics = {}
        for key in ("ns", "bytes", "allocs"):
            values = [rows[c, r, a][key] for r in range(5)]
            ratios = [value / rows[c, r, 0][key] for r, value in enumerate(values)]
            metrics[key] = {"median": statistics.median(values), "paired_relative": round(statistics.median(ratios), 4)}
        report[case][arm] = metrics
print(json.dumps(report, indent=2))
