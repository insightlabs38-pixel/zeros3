#!/usr/bin/env python3
"""Writes MANIFEST.tsv for the published F18 directory: path, bytes, sha256, purpose. usage: make_manifest.py DIR"""
import hashlib, os, sys
D = sys.argv[1]
P = [  # (prefix or suffix rule, purpose); first match wins
    ("README.md", "summary"), ("STATE.md", "state, progress log and decisions made while the owner was away"),
    ("HOLDOUT.md", "holdout selection and acceptance rules frozen before the fetch"),
    ("RECONCILIATION.md", "reconciliation with F14-F17 and DF28-DF31"), ("METHOD.md", "method"),
    ("REPRODUCE.md", "reproduction steps"), ("DECISIONS.md", "decision table, alternatives, gap to production"),
    ("IDEAS.md", "ideas ledger"), ("FINDINGS.tsv", "findings ledger"), ("FINDINGS.jsonl", "findings ledger (JSON lines)"),
    ("FRONTIER_INDEX.md", "frontier index (F15-F18, F14 queue, DF handoffs)"), ("FRONTIER_QUEUE.tsv", "frontier queue"),
    ("patches/", "patch against 48f26a3"), ("code/zeros3_", "engine-side research file (copied into a disposable worktree)"),
    ("code/", "harness or analysis script"), ("raw/recheck", "severe-finding recheck log"),
    ("raw/manifest-", "corpus manifest (public package names, sizes, sha256)"), ("raw/controls", "external control receipts"),
    ("raw/restic", "restic control receipt"), ("raw/price", "pricing experiment"), ("raw/chain-model", "chain model"),
    ("raw/holdout", "frozen holdout lane receipts"), ("raw/explore", "post-holdout exploratory lane receipts"),
    ("raw/", "dev lane receipts, profiles and logs"),
]
rows = []
for root, _, files in os.walk(D):
    for f in files:
        p = os.path.relpath(os.path.join(root, f), D)
        if p == "MANIFEST.tsv":
            continue
        b = open(os.path.join(D, p), "rb").read()
        purpose = next((u for k, u in P if p == k or p.startswith(k)), "other")
        rows.append((p, len(b), hashlib.sha256(b).hexdigest(), purpose))
with open(os.path.join(D, "MANIFEST.tsv"), "w") as o:
    o.write("path\tbytes\tsha256\tpurpose\n")
    for r in sorted(rows):
        o.write("%s\t%d\t%s\t%s\n" % r)
print(len(rows), "files")
