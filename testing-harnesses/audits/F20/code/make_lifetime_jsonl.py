#!/usr/bin/env python3
"""F20: LIFETIME.jsonl from LIFETIME.tsv (one record per lifetime event, kind "event") and the per-lane survival
summaries of the dev and holdout lanes (kind "survival", trace "dev" or "holdout"). Per-epoch receipts stay in
raw/lifetime/LIFETIME.jsonl and raw/lifetime-holdout/LIFETIME.jsonl.
usage: python3 -I make_lifetime_jsonl.py F20_DIR"""
import csv, json, os, sys
D = sys.argv[1]
out = []
for r in csv.DictReader(open(os.path.join(D, "LIFETIME.tsv")), delimiter="\t"):
    out.append(dict(kind="event", **r))
for trace, sub in (("dev", "raw/lifetime"), ("holdout", "raw/lifetime-holdout")):
    for r in csv.DictReader(open(os.path.join(D, sub, "survival.tsv")), delimiter="\t"):
        rec = dict(kind="survival", trace=trace)
        for k, v in r.items():
            try:
                rec[k] = int(v)
            except ValueError:
                try:
                    rec[k] = float(v)
                except ValueError:
                    rec[k] = v
        out.append(rec)
with open(os.path.join(D, "LIFETIME.jsonl"), "w") as f:
    for r in out:
        f.write(json.dumps(r, sort_keys=True) + "\n")
print(len(out), "records")
