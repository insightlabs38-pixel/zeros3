#!/usr/bin/env python3
import json
OUT = "/home/user/wt/audit/testing-harnesses/audits/F17/"
S = "89cf2f4aa700d6db8748e8fdde39de115e260e43"
F = [
 dict(id="F17-001", severity="MEDIUM", cls="LOST_OPTIMIZATION",
  title="Cold packs code every record with one dictionary; assigning records to several dictionaries in the same pack cuts cold pack bytes 2-41% vs 89cf2f4",
  hyp="Track A: which records share a compression context is a separable decision (uncapacitated facility location); several dictionaries per pack beat one COVER dictionary by >= 3% on npm and mixed packs",
  pre="cold tier (tier policy cold + tier rebalance -apply), one pack per family, heterogeneous records (package trees, JSON collections); plan computed offline by an exact MILP over the candidate dictionaries (none, engine sampler, COVER, COVER per extension, sketch/codec-space clusters) from a full trial-encode matrix; research writer patches/F17-X-multidict-cold-research.patch",
  ev="raw/cold-md.jsonl, raw/ctx-matrix.jsonl, raw/ctx-solve-v2.jsonl, raw/ctx-eval-dev.jsonl, raw/holdout/ctx-matrix.jsonl, raw/holdout/ctx-solve.jsonl, raw/holdout/ctx-eval.jsonl, patches/F17-X-multidict-cold-research.patch, code/zeros3_f17_ctx_test.go, code/ufl.py, code/run_cold_md.sh, code/run_cold_all.sh, raw/rootsuite-both.tsv",
  imp="Real cold pack bytes, exact plan vs unmodified 89cf2f4: jsonA 449,661 vs 756,270 (-40.5%), npmA 2,966,786 vs 3,440,856 (-13.8%), mixA 9,692,821 vs 10,625,454 (-8.8%), binA 6,202,103 vs 6,331,778 (-2.0%), holdout H17-npm 4,393,959 vs 4,740,100 (-7.3%). Assignment alone vs one COVER dictionary (F15-I001): dev -4.2/-6.7/-4.4/-1.4%, holdout H17-npm -3.8%, H17-json -24.8%, H17-bin -4.2%, H17-mix MIXPCT (decode-verified totals). 2-14 dictionaries per pack (1.8-6.7% of pack bytes, both copies); a cap of 4 keeps 62-100% of the assignment gain. Unmodified 89cf2f4 `verify -deep` passes every multi-dictionary store (no format change). Costs: the plan needs 62-99 trial encodes per record (matrix 33-678 s per family on 4 cores vs 1.7-20 s base rebalance); remote cold read cost not measured",
  conf="CONFIRMED", status="OPEN",
  nxt="Bounded-CPU writer rule (F17-002, F17-I002, F17-I011) built in the engine and measured on fresh held-out packs with remote cold reads; check gc/repack keep each dictionary record alive while a record names it"),
 dict(id="F17-002", severity="INFO", cls="RESEARCH_NEGATIVE",
  title="No tested cheap rule reaches the exact assignment: the frozen codec-space k-means rule fails holdout; sampled opening comes within 1-3% at 3-10x fewer trial encodes; candidates trained on a sample lose most of the gain",
  hyp="Track A: a cheap rule (km16: codec-space k-means, 17 trial encodes per record) gets within 1.5% of the exact assignment and >= 3% below COVER (A-H1, A-H2 frozen in HOLDOUT.md)",
  pre="same matrices as F17-001; km16 frozen before holdout; sketch-only, sampled opening and encode-free candidates are post-holdout exploratory, scored on existing matrices with candidates trained on the whole pack; the sample-trained lane (dev npmA, jsonA) trains every candidate on a seeded 10% record sample",
  ev="HOLDOUT.md, raw/holdout/ctx-solve.jsonl, raw/holdout/ctx-eval.jsonl, raw/ctx-eval-sketch.jsonl, raw/ctx-cheap.jsonl, raw/ctx-sampled-open.jsonl, raw/holdout/ctx-sampled-open.jsonl, raw/ctx-encfree.jsonl, raw/holdout/ctx-encfree.jsonl, raw/ctx-train-matrix.jsonl, raw/ctx-train-open.jsonl, raw/ctx-cheap-summary.tsv, code/cheap_rules.py, code/sampled_open.py, code/encode_free_candidates.py, code/cheap_summary.py, code/run_ctx_train.sh",
  imp="A-H1 FAIL: km16/COVER 0.976 on H17-npm (H17-mix KMMIXCOVER). A-H2 FAIL: km16/exact 1.058 on H17-json, 1.016 on H17-bin, 1.014 H17-npm (H17-mix KMMIXEXACT). A-H3 PASS: decode-verified totals equal the model on every family. Sketch-only (1 encode per record): npmA -3.1%, jsonA -1.6%, binA -0.2% vs COVER; best k differs by family. Sampled opening at 5% of records (8 families): mean 0.7-3.4% above exact (worst seed 5.7%) at 8-18 trial encodes per record vs 62-99, keeping 9-90% of the gain over COVER; at 10%: 0.6-2.5% at 12-24, 32-96% of the gain. Greedy + local search on the full matrix is within 0.5% of the exact MILP everywhere: the cost is in pricing, not in solving. Encode-free candidates (none, sampler, COVER, per-extension and COVER per sketch cluster, no record coded to train them) keep 67-100% of the exact gain with their full matrix (30-41 trial encodes per record) and, opened on a 5-10% sample, 69-93% where the gain is large (mixA, H17-json, H17-mix) but 12-59% elsewhere, at 5.5-15.2 trial encodes per record. Candidates trained on a 10% record sample keep only 19-31% of the gain (npmA 3,118,858-3,140,441 vs exact 2,967,497 and COVER 3,180,744; jsonA falls back to a single COVER); opening on the training sample itself overfits (npmA 16 dictionaries, 1.8% above the optimum over the same candidates; jsonA 12, 7.8% above)",
  conf="CONFIRMED", status="OPEN",
  nxt="Train candidates on the whole pack without trial encodes (COVER per sketch cluster), open them on a record sample, price with a 16 KiB probe (F17-I011); freeze that rule and test it on a fresh holdout"),
 dict(id="F17-003", severity="LOW", cls="LOST_OPTIMIZATION",
  title="After releases are deleted the optimizer can keep coding survivors against a non-live base (stranded base)",
  hyp="Track B: the optimizer treats a base left behind by deletion as sunk (pinned) and keeps building on it, so the store stays above a fresh layout of the survivors",
  pre="version family with each release its own object (distinct keys), CLI-default optimize policy, delete releases including the chosen hub, prune history, reclaim, optimize again; plan cache off",
  ev="raw/life-dev.jsonl, raw/holdout/life.jsonl, raw/strand-screen.jsonl, raw/strand-screen.tsv, code/zeros3_f17_life_test.go, code/strand_screen.py",
  imp="Dev jq-ver (delete oldest 4 of 8, hub among them): 172,032 vs 147,456 B fresh (+16.7%); planned objective equals current while the engine's own exact per-partition oracle is 15.4% lower. Frozen holdout H17-ver (lodash, delete alternate): not reproduced (151,552 = fresh; B-H1 FAIL). Screen over deletion subsets: H17-ver SCREENHVER; ts-js 1 of 14 subsets >= 1.05x fresh; jq-ver SCREENJQ; vue-roll SCREENVUE. Package stores: absent (npmA packs equal a fresh store after deleting half)",
  conf="CONFIRMED", status="OPEN",
  nxt="Use the exact per-partition oracle when a partition holds a non-live node (F17-I004, bounded option product) and recheck on DF30's close (DF30 changes objective and write price)"),
 dict(id="F17-004", severity="INFO", cls="RESEARCH_TRADEOFF",
  title="A pin-free search start clears stranded-base plans on lodash but few on jQuery, and makes vue rolling retention worse",
  hyp="Track B: an extra arborescence start that may not base on non-live nodes (roots priced 0, depth-feasible re-hang, local search; kept only if better) closes the stranded-base gap without regressing any step",
  pre="patches/F17-research-pinfree.patch on 89cf2f4 (switch ZEROS3_F17_PINFREE=1 or policy field; default off); same scenarios as F17-003 and F17-005",
  ev="patches/F17-research-pinfree.patch, raw/life-dev.jsonl, raw/holdout/life.jsonl, raw/holdout/roll.jsonl, raw/strand-screen.tsv, raw/roll-dev2.jsonl, code/run_pat_tests.sh, ROOTSUITE",
  imp="Dev jq-ver: store 172,032 -> 155,648 B (fresh 147,456). Frozen holdout: changed no plan (B-H2, B-H3, B-H4 PASS by equality). H17-ver screen: allocation better in 3 of 62 subsets, worse in 0, plans above exact oracle +1% 6 -> 0; JQSTART. Rolling dev2 sum allocation vs clairvoyant: jquery 1.073 -> 1.052x, vue 1.082 -> 1.098x (worse). Targeted optimizer suites (B6, B7, B10, authority) pass with the start off and on; the root suite with both F17 engine patches applied (default off) has 0 failures (1,888 pass, 239 env-gated skips)",
  conf="CONFIRMED", status="OPEN",
  nxt="Explain the vue regression (per-epoch hub choices) before any integration; compare with the exact oracle on the same lanes"),
 dict(id="F17-005", severity="LOW", cls="LOST_OPTIMIZATION",
  title="Eager optimization under rolling retention stays 2-8% above a clairvoyant layout; about half is non-pack bytes and incumbency pricing is not the cause",
  hyp="Track C: eager per-epoch optimization under rolling retention stays within a few percent of re-optimizing each window from scratch; the exact per-partition oracle bounds what a better search recovers",
  pre="releases arrive oldest first as separate objects; keep the newest W (dev2 W=4, holdout W=3), delete/prune/reclaim, optimize every epoch; clairvoyant control = the same window put into a fresh store and optimized",
  ev="raw/roll-dev2.jsonl, raw/roll-hyst.jsonl, raw/holdout/roll.jsonl, code/run_roll.sh, code/run_roll_alg.sh, code/run_hyst.sh",
  imp="Sum allocation over epochs vs clairvoyant: jquery 1.073x, vue 1.082x (dev2), H17-ver 1.023x (holdout, W=3). Pack bytes alone 1.045x and 1.062x: about half the gap is journal/metadata (F16-004). MigrationWeight and MinGain near 0: 1.070x and 1.095x; MigrationWeight 1: 1.051x (writes 70,048 vs 114,901 B) and 1.114x. Exact per-partition oracle: packs 1.013x (jquery) and 1.049x (vue) at 8.6x and 26x the optimize CPU",
  conf="CONFIRMED", status="OPEN",
  nxt="Lifetime-aware hub choice (F17-I005) and bounded recourse re-plan (F17-I006) against the clairvoyant control; journal part goes with F16-I012"),
 dict(id="F17-006", severity="LOW", cls="LOST_OPTIMIZATION",
  title="Deleting objects grows the visibility journal: 41% of the store after deleting half a package tree (1.41x a fresh store)",
  hyp="F16-004 at lifecycle scale: deletes append to a never-compacted journal while packs shrink to a fresh store's size",
  pre="H17-npm put, optimize, delete half the objects, prune history, reclaim",
  ev="raw/holdout/life.jsonl (by_dir), raw/life-dev.jsonl",
  imp="H17-npm after deleting half: 4,456,448 vs 3,158,016 B fresh (1.41x); journal 1,806,336 B (41%), up from 1.02 MB before the deletes; packs equal a fresh store",
  conf="CONFIRMED", status="TRANSFERRED",
  nxt="Measure F16-I012's sealed compressed journal segments under this delete scenario"),
 dict(id="F17-007", severity="INFO", cls="RESEARCH_NEGATIVE",
  title="A unit-local base policy does not bound retirement coupling: it removes all deltas on version mirrors and changes nothing on packages",
  hyp="Restricting deltas to versions of the same unit bounds how far a deletion can strand a base",
  pre="jq-ver with distinct keys per release (each release its own unit); npmA package units",
  ev="raw/life-dev.jsonl",
  imp="jq-ver unit-local: 708,608 vs 196,608 B (no deltas possible); npmA: all 26 deltas were already inside one package",
  conf="CONFIRMED", status="CLOSED", nxt="None"),
 dict(id="F17-008", severity="INFO", cls="RESEARCH_NEGATIVE",
  title="DF27's eager-vs-bounded path dependence does not reproduce on caniuse-json",
  hyp="DF27 held-out result: bounded online maintenance ends 1.150x the eager store because plans are path-dependent",
  pre="DF27 lifecycle test with ZEROS3_DF27_ONLY=caniuse-json (patches/F17-df27-family-subset.patch); the GNU families of DF27 were unreachable from this host (403)",
  ev="raw/df27-caniuse.jsonl, patches/F17-df27-family-subset.patch, code/run_df27.sh",
  imp="Eager 1,069,056 vs bounded 1,064,960 B (bounded 0.996x)",
  conf="UNCONFIRMED", status="OPEN",
  nxt="Rerun on DF27's held-out families from a host that reaches them"),
 dict(id="F17-009", severity="INFO", cls="RESEARCH_POSITIVE",
  title="The engine's coded size is an exact planning model: per-record trial-encode costs predict decode-verified pack bytes to the byte and real cold packs within 0.05%",
  hyp="A planner can price context choices offline without approximation error",
  pre="LZRC 64 KiB restartable blocks primed by a 32 KiB dictionary, raw-fallback rule, record framing and both dictionary copies included in the model",
  ev="raw/ctx-eval-dev.jsonl, raw/holdout/ctx-eval.jsonl, raw/cold-md.jsonl",
  imp="Dev: 28 of 28 evaluated assignments equal the model to the byte; holdout: every family equal; real cold packs (cover, km16, exact) within 0.05% of the model",
  conf="CONFIRMED", status="CLOSED",
  nxt="Use as the oracle for any cheap writer rule (F17-002)"),
]
cols = ["id", "severity", "class", "title", "source_sha", "hypothesis", "preconditions", "evidence_path", "impact", "confidence", "status", "next_step"]
def row(f):
    return {"id": f["id"], "severity": f["severity"], "class": f["cls"], "title": f["title"], "source_sha": S,
            "hypothesis": f["hyp"], "preconditions": f["pre"], "evidence_path": f["ev"], "impact": f["imp"],
            "confidence": f["conf"], "status": f["status"], "next_step": f["nxt"]}
import sys
subs = dict(a.split("=", 1) for a in sys.argv[1:])
rows = []
for f in F:
    r = row(f)
    for k in r:
        for a, b in subs.items(): r[k] = r[k].replace(a, b)
    rows.append(r)
left = [k for r in rows for k in subs.keys() if False]
import re
for r in rows:
    for v in r.values():
        if re.search(r"\b(MIXPCT|KMMIX\w+|SCREEN\w+|JQSTART|ROOTSUITE)\b", v): print("PLACEHOLDER LEFT", r["id"], file=sys.stderr)
with open(OUT + "FINDINGS.tsv", "w") as fo:
    fo.write("\t".join(cols) + "\n")
    for r in rows: fo.write("\t".join(r[c].replace("\t", " ") for c in cols) + "\n")
with open(OUT + "FINDINGS.jsonl", "w") as fo:
    for r in rows: fo.write(json.dumps(r) + "\n")
print(len(rows), "findings")
