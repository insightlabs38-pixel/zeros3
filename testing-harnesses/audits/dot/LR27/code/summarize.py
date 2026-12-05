"""Convert a scored Go -v invocation to durable median and raw CSV tables."""
import csv
from collections import defaultdict
import pathlib
import re
import statistics
import sys

raw, out = map(pathlib.Path, sys.argv[1:3])
out.mkdir(parents=True, exist_ok=True)
lanes = defaultdict(list)
for line in raw.read_text().splitlines():
    case = re.match(r"=== RUN +TestLR27TinyObjects/([^/]+)/([^/]+)$", line)
    if case:
        family, lane = case.groups()
        continue
    measure = re.search(r" (LR27(?:STAGE|INGEST|MAINT|CODEC|GROUP|SIGNED|HIGH)) (.*)", line)
    if measure:
        tag, data = measure.groups()
        props = dict(re.findall(r"(\w+)=([^ ]+)", data))
        row = {"family": family, "lane": lane, "case": tag}
        for key, val in props.items():
            row[key] = int(val) if val.lstrip("-").isdecimal() else val
        lanes[tag].append(row)
assert lanes, "no usable observations"
fields = dict(LR27STAGE=("phase",), LR27CODEC=("level", "dict"), LR27GROUP=("width",), LR27MAINT=("pass",))
for tag, rows in lanes.items():
    keys = ("family", "lane", *fields.get(tag, ()))
    allfields = list(dict.fromkeys(key for row in rows for key in row))
    groups = defaultdict(list)
    for row in rows:
        groups[tuple(row[k] for k in keys)].append(row)
    assert len({len(x) for x in groups.values()}) == 1, (tag, {len(x) for x in groups.values()})
    with (out / f"{tag.lower()}-raw.csv").open("w") as f:
        w = csv.DictWriter(f, allfields, lineterminator="\n")
        w.writeheader()
        w.writerows(rows)
    with (out / f"{tag.lower()}-median.csv").open("w") as f:
        cols = [k for k in allfields if k not in (*keys, "case", "path", "expired")]
        w = csv.writer(f, lineterminator="\n")
        w.writerow([*keys, "reps", *cols])
        for k, values in sorted(groups.items()):
            w.writerow([*k, len(values), *(int(statistics.median(v[c] for v in values)) for c in cols)])
