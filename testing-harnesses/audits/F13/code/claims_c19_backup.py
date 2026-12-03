#!/usr/bin/env python3
"""F13 claim audit: C19's independent backup controls, with and without each
repository's empty-repository allocation (init phase), from C19's own summary.

Usage: python3 -I claims_c19_backup.py <src>/testing-harnesses/competitive/c19/results/summary.jsonl
"""
import json, sys

rows = {}
for line in open(sys.argv[1]):
    r = json.loads(line)
    if r.get("scoreboard") == "backup":
        rows[(r["family"], r["system"], r["phase"], r.get("revision"))] = r["allocated_bytes"]["median"] / 1024
print("family system init_KiB maintenance_KiB (C19 README figure) marginal_KiB init_share")
for fam in ("sqlite", "volume", "volume-incremental"):
    for sy in ("restic", "kopia", "borg"):
        i, m = rows[(fam, sy, "init", None)], rows[(fam, sy, "maintenance", None)]
        print(f"{fam} {sy} {i:.0f} {m:.0f} {m - i:.0f} {i / m:.3f}")
