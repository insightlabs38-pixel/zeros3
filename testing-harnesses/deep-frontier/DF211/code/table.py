#!/usr/bin/env python3
"""table.py FILE: medians of lab.py's rounds"""
import json, statistics, sys

rows = [json.loads(l) for l in open(sys.argv[1])]
print(len(rows), "rounds")
print({k: statistics.median(r[k] for r in rows) for k in rows[0] if k not in ("cost", "round")})
for name in rows[0]["cost"]:
    print("%-16s" % name, {k: round(statistics.median(r["cost"][name].get(k, 0) for r in rows), 3) for k in rows[0]["cost"][name]})
