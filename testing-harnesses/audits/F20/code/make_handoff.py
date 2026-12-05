#!/usr/bin/env python3
"""Writes HANDOFF.tsv and HANDOFF.jsonl for the published F20 directory. usage: make_handoff.py DIR"""
import json, os, sys
D = sys.argv[1]
COLS = ["id", "to", "item", "findings_ideas", "disposition", "acceptance_test", "priority"]
H = [
    ("F20-H01", "release and CI builds (owner)", "Build release and CI executables with -trimpath -buildvcs=false (version via -ldflags -X) so a rebuild of unchanged Go sources keeps the plan cache",
     "F20-001, F20-002, F20-I001", "INTEGRATE_CANDIDATE (build pipeline, no engine change)",
     "two builds of one commit in two paths and one after a doc-only commit have the same SHA-256; on the F20 trace the doc-only upgrade epoch's optimize CPU is within noise of a no-upgrade lane", "1"),
    ("F20-H02", "plan cache (DF track)", "Semantic producer identity with a CI digest guard, factored F entries and a fail-fast canary",
     "F20-003, F20-004, F20-005, F20-006, F20-012, F20-I002, F20-I005, F20-I012, F20-I013", "DEEPEN",
     "guard test fails on mutant m1 and passes doc and CLI commits; holdout-style lanes exact with plans identical to cache-off; upgrade-schedule optimize CPU <= 0.85x executable identity; 0 canary false failures; no stale hit served after a failed sample", "4"),
    ("F20-H03", "plan cache (DF track)", "Budget rule: replace refuse-when-full by value-ranked eviction (or cost-aware GDS) so delta options survive a small budget",
     "F20-008, F20-I008, F20-I009", "DEEPEN (passed its frozen dev test)", "on a holdout trace at 8 and 16 MiB the value rule's optimize CPU excess over unbounded is <= 60% of the engine rule's, plans identical to cache-off, every version exact; plan-cache and space-gate tests pass with the rule on", "3"),
    ("F20-H04", "plan cache (DF track)", "Keep the immediately previous generation's entries for a bounded rollback window instead of all unused entries",
     "F20-007, F20-I004", "DEEPEN",
     "rollback epoch excess <= 25% of the saving with final cache bytes <= 1.5x the default lane's (retain-all: 2.1-6.8x)", "5"),
    ("F20-H05", "owner", "Decide whether derived state of deleted or pruned content (plan-cache sketches, hashes, layouts) falls under any purge or erasure contract before any longer retention is adopted",
     "F20-010, F20-I014", "HOLD (owner decision)", "a retention design states its purge path; a test deletes and gcs a content and finds no entry keyed by it", "6"),
    ("F20-H06", "F21", "Pruned-base reservoir for multi-line release histories (falsification first)",
     "F20-009, F20-I016, F21_GATE.md", "GO for F21 (gate)", "F21 step 1: natural vs best-live base bytes for maintenance-line arrivals of five packages; stop NEGATIVE if under 1% or dominated by pool byte-time", "7"),
    ("F20-H07", "owner", "F8-002 HIGH (restored store copy reads 2 of 6 acknowledged objects missing) carried unchanged from F19-H01; not re-run in F20",
     "F8-002, F19-H01", "OPEN (owner decision)", "F8 code/e2_fscopy_backup.sh: a restored copy reads all 6 acknowledged objects, or refuses collect", "1"),
    ("F20-H08", "plan cache (DF track)", "Output-based cache identity: key by cache version + policy + inputs, key only non-default policy switches, and add a CI golden check that regenerates a fixed corpus's analysis and fails when any entry changes without a version bump",
     "F20-004, F20-I021, F20-I022, F20-I013", "DEEPEN",
     "rerun the X1 retrospective on a second snapshot: upgrades that change no entry keep the whole cache; the golden check fails on mutant m1 and on a deliberate one-field change of each kind; DF25- and DF30-style switch additions leave keys unchanged", "2"),
]
with open(os.path.join(D, "HANDOFF.tsv"), "w") as t, open(os.path.join(D, "HANDOFF.jsonl"), "w") as j:
    t.write("\t".join(COLS) + "\n")
    for h in H:
        t.write("\t".join(h) + "\n")
        j.write(json.dumps(dict(zip(COLS, h))) + "\n")
print(len(H), "handoff rows")
