#!/usr/bin/env python3
"""Read a native LR706 receipt and print measured results / an I/O-work model."""
import sys
from collections import defaultdict
from statistics import median
from pathlib import Path

rows = defaultdict(lambda: defaultdict(lambda: defaultdict(list)))
for line in Path(sys.argv[1]).read_text().splitlines():
    if "LR706 row " not in line:
        continue
    fields = dict(s.split("=") for s in line.split("LR706 row ", 1)[1].split())
    group = fields["source"], int(fields["size"]), fields["raw"]
    mode, span = fields["mode"], fields["span"] == "true"
    count = 4 * int(fields["rows"])
    rows[group][mode][span].append(
        (int(fields["bytes"]) / count, int(fields["cpu"]) / count, int(fields["native"]))
    )

def lane(v):
    assert len(v) == 5
    assert len({(x[0], x[2]) for x in v}) == 1
    return v[0][0], median(x[1] for x in v), v[0][2]

for key, modes in sorted(rows.items()):
    print(*key)
    qualities = {}
    assert set(modes) == {"independent", "stock-size", "native-eligible"}
    for m, variants in modes.items():
        full, span = lane(variants[False]), lane(variants[True])
        qualities[m] = full[:2], span[:2]
        print(f"  {m:<17} full {full[0]:8.1f} bytes {full[1]/1000:7.2f} CPU-us"
              f"  range {span[0]:8.1f} bytes {span[1]/1000:7.2f} CPU-us  native {span[2]:2}")
    for p in (0, .25, .75, .95):
        for rate in (12.5, 125, 1000):
            scores = {
                m: ((1-p)*(full[1] + full[0]*1000/rate)
                    + p*(span[1] + span[0]*1000/rate))
                for m, (full, span) in qualities.items()
            }  # Rate is in decimal MB/s; score is service work, not a latency prediction.
            best = min(scores, key=scores.get)
            ratio = scores[best] / scores["stock-size"]
            print(f"    span {p:.2f} MB/s {rate:6g} {best:<17} vs stock-size {ratio:.3f}")
