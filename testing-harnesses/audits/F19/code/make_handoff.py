#!/usr/bin/env python3
"""Writes F19 HANDOFF.tsv and HANDOFF.jsonl (same rows). usage: python3 -I make_handoff.py OUTDIR"""
import json, sys
H = ["id", "to", "item", "findings_ideas", "disposition", "acceptance_test", "priority"]
R = [
 ("F19-H01", "owner", "Decide the store-copy identity / remote retention floor; F8-002 HIGH still reproduces at 195bb29", "F19-011, F18-006, F8-002", "OPEN (owner decision)", "F8 code/e2_fscopy_backup.sh: a restored copy reads all 6 acknowledged objects, or refuses collect", "1"),
 ("F19-H02", "optimizer (DF track)", "Re-plan from CDC beside the incumbent per partition; keep the better plan", "F19-003, F19-I009", "DEEPEN", "dev esb-elf ard/epoch state plans <= 5.92 MB; holdout ng-mjs epoch plans <= 62,121 B; ts-js epoch keeps its 4.3% advantage; reads exact", "2"),
 ("F19-H03", "optimizer / DF27 scheduler", "Persist a per-key arrival resemblance verdict and exclude settled families from deferred and serve-time passes", "F19-009, F19-005, F19-I006", "DEEPEN", "fresh holdout with large non-delta binaries: >= 10% less optimize CPU at identical final bytes, 0 families excluded that the full pass would change", "3"),
 ("F19-H04", "history / prune", "Prune repair: re-encode a root left stranded by a keep-last prune", "F19-003, F19-I008", "DEEPEN", "dev esb-elf incremental lanes end within 1% of the family Sopt after prune + repair", "4"),
 ("F19-H05", "ingest", "Fuse the arrival sketch into the CDC v1 gear pass", "F19-005, F19-I015", "DEEPEN", "sketch overhead < 10% of PUT CPU for > 1 MB objects; same verdicts as code/zeros3_f19_test.go f19Sketch", "5"),
 ("F19-H06", "optimizer", "Benefit-aware pass budgeting (price a family's expected benefit before analysis)", "F19-010, F19-I014", "DEEPEN", "holdout: same bytes with npmB analysed at a fraction of 13.5 CPU-s, or a documented benefit cutoff", "6"),
 ("F19-H07", "ingest / write path", "Arrival-time reverse delta as a deferred worker", "F19-001, F19-I001", "HOLD (after F19-H03)", "with settled exclusion: total CPU (arrival + later pass) <= store-then-optimize, >= 40% retained at arrival", "7"),
 ("F19-H08", "none", "Inline ingest-time delta, re-root at arrival, forward delta at arrival", "F19-004, F19-006, F19-008", "REJECT", "-", "-"),
]
out = sys.argv[1]
with open(f"{out}/HANDOFF.tsv", "w") as t, open(f"{out}/HANDOFF.jsonl", "w") as j:
    t.write("\t".join(H) + "\n")
    for r in R:
        t.write("\t".join(r) + "\n"); j.write(json.dumps(dict(zip(H, r))) + "\n")
print(len(R), "handoff rows")
