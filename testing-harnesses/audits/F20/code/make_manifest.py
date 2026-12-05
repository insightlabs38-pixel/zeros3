#!/usr/bin/env python3
"""Writes MANIFEST.tsv for the published F20 directory: path, bytes, sha256, purpose. usage: make_manifest.py DIR"""
import hashlib, os, sys
D = sys.argv[1]
P = [  # (prefix rule, purpose); first match wins
    ("README.md", "summary"), ("STATE.md", "state, lease and progress log"),
    ("HOLDOUT.md", "holdout selection and hypotheses frozen before the fetch"),
    ("RECONCILIATION.md", "reconciliation with F19, DF24, DF28 and the DF39 pin"), ("METHOD.md", "method"),
    ("REPRODUCE.md", "reproduction steps"), ("DECISIONS.md", "decisions, decision table, gap to production"),
    ("IDEAS.md", "ideas ledger"), ("FINDINGS.tsv", "findings ledger"), ("FINDINGS.jsonl", "findings ledger (JSON lines)"),
    ("HANDOFF.tsv", "handoff to development and owner"), ("ARTIFACTS.tsv", "inventory of derived state"),
    ("LIFETIME.tsv", "artifact transition table (event -> outcome)"), ("LIFETIME.jsonl", "LIFETIME.tsv events and per-lane survival summaries (JSON lines)"),
    ("F21_GATE.md", "F21 gate verdict"),
    ("patches/", "research patch series (format-patch) against a87a40f"),
    ("code/zeros3_", "engine-side research test file (copied into a disposable worktree)"),
    ("code/pcident", "static closure digest tool (go/types)"), ("code/", "harness or analysis script"),
    ("raw/holdout", "frozen holdout lane receipts"), ("raw/lanes4", "research patch 4 lane receipts"),
    ("raw/retro", "X1 retrospective receipts"), ("raw/poison", "poisoned-entry receipts"),
    ("raw/capacity", "capacity replay (model)"), ("raw/lifetime", "entry survival receipts"),
    ("raw/lines", "registry publish-order probe (F21 gate)"), ("raw/guard", "digest guard receipts"),
    ("raw/manifest-", "corpus manifest (public package names, sizes, sha256)"), ("raw/builds", "build identity receipts"),
    ("raw/", "dev lane receipts and logs"),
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
        o.write("\t".join(map(str, r)) + "\n")
print(len(rows), "files,", sum(r[1] for r in rows), "bytes")
