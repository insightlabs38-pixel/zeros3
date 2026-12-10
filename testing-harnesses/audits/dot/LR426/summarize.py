"""Paired exact signed replay ratios. One regime and source build per log."""
from argparse import ArgumentParser
from collections import defaultdict
from pathlib import Path
from statistics import median

p = ArgumentParser()
p.add_argument("log", type=Path)
p.add_argument("--arm", default="window")
p.add_argument("--count", default="signed")
p.add_argument("--round", default="round")
p.add_argument("--cohorts", default="cap,regime")
p.add_argument("--metrics", default="cpu,alloc")
p.add_argument("--baseline", default="0")
args = p.parse_args()
metrics = args.metrics.split(",")
groups = defaultdict(lambda: defaultdict(dict))
signed = 0
for line in args.log.read_text().splitlines():
    if f" {args.count}=" not in line or f" {args.arm}=" not in line:
        continue
    fields = dict(term.split("=", 1) for term in line.split(": ", 1)[1].split())
    cohort = tuple(fields[k] for k in args.cohorts.split(","))
    arms = groups[cohort]
    i = int(fields[args.round])
    family = arms[fields[args.arm]]
    assert i not in family, f"duplicate round for {cohort!r}"
    family[i] = fields
    signed += int(fields[args.count])
assert groups, "no signed receipts for this arm"
for cohort, arms in sorted(groups.items()):
    base = arms[args.baseline]
    for name, arm in sorted(arms.items()):
        assert set(arm) == set(base), f"unpaired rounds for {cohort!r}, arm {name}"
        ratios = []
        for m in metrics:
            values = [int(v[m]) / int(base[r][m]) for r, v in arm.items()]
            ratios.append((m, round(min(values), 3), round(median(values), 3), round(max(values), 3)))
        keys = [k for k in ("pqt", "sst", "roots", "winhits", "winmiss", "winbytes", "charges", "try", "refuse") if k in next(iter(arm.values()))]
        observed = {k: sorted({int(v[k]) for v in arm.values()}) for k in keys}
        print(*cohort, name, ratios, observed, "signed", sum(int(v[args.count]) for v in arm.values()))
print("total timed signed", signed)
