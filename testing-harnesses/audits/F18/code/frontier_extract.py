#!/usr/bin/env python3
"""Extract every idea row (ID, mechanism, status) and every finding (ID, severity, class, status) from the F15-F18
ledgers into one TSV, the seed of FRONTIER_QUEUE.tsv. Ledgers are read, never modified.
usage: frontier_extract.py AUDITS_DIR OUT.tsv"""
import csv, re, sys
root, out = sys.argv[1], sys.argv[2]
rows = []
for b in ["F15", "F16", "F17", "F18"]:
    try:
        for line in open(f"{root}/{b}/IDEAS.md", encoding="utf-8"):
            if not re.match(rf"^\| {b}-I\d+ ", line):
                continue
            cols = [c.strip() for c in line.strip().strip("|").split(" | ")]
            mech = re.sub(r"\*\*", "", cols[1])
            rows.append([cols[0], b, "idea", re.sub(r"\s+", " ", mech)[:160], cols[2][:80]])
    except FileNotFoundError:
        pass
    try:
        with open(f"{root}/{b}/FINDINGS.tsv", encoding="utf-8") as f:
            for r in csv.DictReader(f, delimiter="\t"):
                rows.append([r["id"], b, f"finding {r['severity']} {r['class']}", r["title"][:160], r["status"][:80]])
    except FileNotFoundError:
        pass
with open(out, "w", encoding="utf-8") as f:
    w = csv.writer(f, delimiter="\t", lineterminator="\n")
    w.writerow(["id", "batch", "kind", "title", "status_in_ledger"])
    w.writerows(rows)
print(len(rows), "rows")
