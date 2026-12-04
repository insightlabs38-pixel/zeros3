#!/usr/bin/env python3
"""Writes F18 FINDINGS.tsv and FINDINGS.jsonl (same rows). usage: make_findings.py OUTDIR"""
import json, sys
SRC = "48f26a382e7d17e25d8c103a8df2f68284f38b4a"
H = ["id", "severity", "class", "title", "source_sha", "hypothesis", "preconditions", "evidence_path", "impact",
     "confidence", "status", "next_step"]
F = [
 dict(id="F18-001", severity="MEDIUM", cls="LOST_OPTIMIZATION",
      title="Offline optimize at CLI defaults spends most of its CPU collecting garbage: the 192 MiB soft limit sits below the optimizer's live heap",
      hyp="Track A: the CLI's runtime policy (GOGC=25, debug.SetMemoryLimit(-max-memory-mib 192)) is below the optimizer's live heap (median 389, max 560 MiB on dev), so the collector runs continuously; lifting the limit gives the identical plan and bytes at a fraction of the CPU",
      pre="`zeros3 authority optimize -apply` through the CLI (env GOMEMLIMIT/GOGC unset) on a store whose optimizer heap exceeds 192 MiB (dev 155 MB, holdout 192 MB logical); in-process callers are unaffected",
      ev="raw/engine-dev.jsonl; raw/matrix-gc.jsonl (+ default-gctrace stderr); raw/prof-dev-default.pprof; raw/matrix-adapt.jsonl; raw/holdout.jsonl (default, limoff, adapt); patches/F18-001_adaptive_soft_limit.patch",
      imp="{H1}",
      conf="CONFIRMED", status="PATCH_READY (INTEGRATE_CANDIDATE)",
      nxt="review and integrate the adaptive limit (limit never below -max-memory-mib, follows live x (1+GOGC/100)); decide whether -max-memory-mib is a hard budget (then F18-I002); measure migrate and repack (F18-I015)"),
 dict(id="F18-002", severity="LOW", cls="LOST_OPTIMIZATION",
      title="Every candidate is trial-encoded at three COPY localities (0, 32, 256) although one nearly always gives the plan's bytes",
      hyp="Track A: memOpts encodes each candidate base at localities 0, 32 and 256 and keeps all as options; locality 32 alone (or the locality with the smallest estimate) reaches the same final store at ~0.6x CPU",
      pre="offline optimize, no soft limit (otherwise F18-001 dominates); version families and npm collections",
      ev="raw/matrix-knobs2.jsonl; raw/matrix-gate.jsonl (g-loc, g-loc32); raw/matrix-fam.jsonl; raw/price-dev.jsonl; raw/holdout.jsonl (loc32, gloc)",
      imp="{H3}", conf="{H3conf}", status="OPEN",
      nxt="{H3next}"),
 dict(id="F18-003", severity="INFO", cls="RESEARCH_NEGATIVE",
      title="H-A refuted: one cheaply chosen base per object keeps only 63-82% of the optimizer's byte reduction (needed >= 90%); the program estimate misprices programs because it ignores the encoder's residual transform",
      hyp="Track A: >= 90% of the reduction at <= 10% of the CPU with one base per object chosen by coverage (-candidates 1) or by the engine's own program estimate (estimate gate K=1, 2)",
      pre="offline optimize without soft limit, dev and holdout stores; estimate = dwDcoreEstimateProgram on the matcher program",
      ev="raw/matrix-knobs2.jsonl (k-cand1); raw/matrix-gate.jsonl (g-est1, g-est2); raw/price-dev.jsonl + code/price_analyze.py; raw/holdout.jsonl (est1, cand1)",
      imp="{H4}", conf="CONFIRMED", status="CLOSED",
      nxt="encoder-aware estimate (F18-I005); adopt gating only if per-target ranking loss < 1%"),
 dict(id="F18-004", severity="{H7sev}", cls="LOST_OPTIMIZATION",
      title="The global search returns a plan worse in its own objective than a feasible plan over its own options on small version partitions",
      hyp="Track A/B: with the same encoder and a superset of candidates (default discovery plus the 4 nearest newer same-key versions), the search keeps the default plan (esb-elf objective 11,300,157) while newest-anchored candidates alone yield 10,883,753 (-3.7%); local search stops after 6-11k of 400k evaluations and the exact small-partition pass is capped at 2^10 combinations with read pricing",
      pre="per-family store with one partition of 6-8 versions; read-priced objective (ReadWeight 20); depth <= 2",
      ev="raw/matrix-fam.jsonl, raw/matrix-fam5.jsonl (+ .optimize.json: planned objective, options, evals); raw/holdout-fam.jsonl; raw/explore-fam.jsonl, raw/explore.jsonl (level start); raw/holdout2.jsonl (R2-2); code/zeros3_f18gate.go (ADDNEXT, LEVELSTART)",
      imp="{H7}", conf="{H7conf}", status="{H7status}",
      nxt="{H7next}"),
 dict(id="F18-005", severity="INFO", cls="RESEARCH_NEGATIVE",
      title="An exact chain-layout model over pairwise trial bytes is not the planner's objective: its optimum is far worse in the engine",
      hyp="Track B: the exact depth-2 optimum of a model (edge = min trial DEFLATE bytes, root = zlib-6) is a valid target for the planner (model says the engine plan is 8-85% above optimum)",
      pre="per-family stores, model optimum offered through the plan hook",
      ev="raw/chain-model-dev.jsonl; raw/plan-model-dev.tsv; raw/matrix-fam.jsonl (:model lanes); raw/chain-model-holdout.jsonl",
      imp="{H6}", conf="CONFIRMED", status="CLOSED",
      nxt="rebuild the model on the engine's own option prices before using it for planner claims (F18-I009)"),
 dict(id="F18-006", severity="HIGH", cls="DATA_LOSS (recheck of F8-002)",
      title="Recheck at 48f26a3: F8-002 still reproduces: a store copy restored after the original's prune and remote collect reads 2 of 6 acknowledged objects as missing",
      hyp="F8-002 (HIGH, store-copy identity) is unchanged by DF29-DF31 (DF31 README: needs an owner decision, untouched)",
      pre="remote tier configured; filesystem copy of the store taken as a backup; original prunes and runs remote collect; the copy is restored and read",
      ev="raw/recheck-severe-48f26a3.log (F8 code/e2_fscopy_backup.sh unchanged, real binary zeros3-base)",
      imp="k000 and k001 unreadable after restore (remote pack deleted); oracle ok=4 bad=2; same as F8 and F14 rechecks",
      conf="CONFIRMED", status="OPEN (owner decision: per-copy identity and remote retention floor, F14 queue DF29.2)",
      nxt="owner decides the floor; implement per-copy epoch so a restored copy refuses collect; gate F8 E2"),
 dict(id="F18-007", severity="INFO", cls="ALREADY_FIXED (recheck)",
      title="Recheck at 48f26a3: F14-001 (CRITICAL) is fixed: remote collect refuses when live data is missing and deletes nothing{F8001title}",
      hyp="the F14-001 fix integrated at 8915546 (ancestor of 48f26a3) holds on the real binary",
      pre="remote tier; one or all local stubs of a live pack lost before collect",
      ev="raw/recheck-severe-48f26a3.log (F14 code/x3_collect_lost_stub.sh one|all){F8001ev}",
      imp="collect: 'live data is missing or damaged ... nothing deleted'; after restoring the local copy all 6 objects read exactly; verify -deep clean{F8001imp}",
      conf="ALREADY_FIXED", status="CLOSED", nxt="keep the regression tests"),
 dict(id="F18-008", severity="INFO", cls="RESEARCH_TRADEOFF",
      title="Delta orientation and read cost: newest-anchored same-key bases keep the default's bytes, oldest-anchored lose a quarter; history reads after optimize cost 3-8x the CDC store",
      hyp="Track B: newest-anchored (reverse) chains cost no bytes against the engine's free discovery and keep latest reads delta-free; forward chains lose",
      pre="versioned keys held as native retained history; same-key candidates only (hook), engine pricing and search",
      ev="raw/matrix-hooks2.jsonl; raw/matrix-fam.jsonl; raw/holdout.jsonl and raw/holdout-fam.jsonl (prevN, nextN); F18_READ rows (3 timed repeats)",
      imp="{H5}", conf="CONFIRMED", status="OPEN",
      nxt="write-time reverse deltas (F18-I010); per-request decoded-base cache for history listings (F18-I014)"),
 dict(id="F18-009", severity="INFO", cls="RESEARCH_POSITIVE",
      title="External controls: the optimized store is 0.65-0.73x restic, but version-family stores are 1.2-3.2x a zstd --patch-from chain; roots pay mostly for coding each CDC chunk on its own",
      hyp="headroom check: matched controls on the same inputs (every member decoded and SHA-256 checked)",
      pre="zstd 1.5.5 -19 --long=27 --patch-from chains and xdelta3 -9, both orientations; restic 0.17.3 backup of the same split",
      ev="raw/controls-dev.jsonl; raw/restic-dev.jsonl; raw/controls-holdout.jsonl; raw/restic-holdout.jsonl; raw/rootsplit.jsonl (root-only stores, per-block and predecessor-primed controls)",
      imp="{CTL}", conf="CONFIRMED for the controls; the root attribution is PROBABLE (its per-block control uses zstd, not the engine coder)", status="OPEN",
      nxt="prototype a chained root record (each chunk primed with its predecessor's last 32 KiB) and measure root bytes and random-read decode cost (F18-I016)"),
    dict(id="F18-010", severity="LOW", cls="LOST_OPTIMIZATION",
      title="Discovery never offers a version its key's forced root: offering it shrinks the holdout store by 1.58% (bcd-json family 29%), confirmed on a second frozen holdout (three-js 3.8%), no family worse",
      hyp="Track A/B: under -order newest a key's newest version stays CDC (a root that costs no depth), but discovery shortlists bases by pairwise estimate, where the newest ranks last for a hub version (the best base of its neighbours); the plan then keeps the hub as a second root. Offering the newest (or the nearest newer versions) lets the search encode the hub against the root",
      pre="a key with >= 3 retained versions whose middle version is its neighbours' best base and is itself closer to them than to the newest; default -order newest; observed on bcd-json and vue-js (holdout), not on the dev families",
      ev="raw/holdout.jsonl (union), raw/holdout-fam.jsonl (addnext4) + .optimize.json (plans) + .optimize.stderr (added=3); raw/price-holdout.jsonl (bcd-json 5.6.10: the newest ranks last of 5 by estimate and by trial bytes); raw/explore.jsonl, raw/explore-fam.jsonl (ADDROOT); raw/holdout2.jsonl (frozen R2-1, R2-3); code/zeros3_f18gate.go",
      imp="{AR}", conf="{ARconf}", status="OPEN",
      nxt="{ARnext}"),
]


def write(out, fill):
    rows = []
    for f in F:
        r = {k: (v.format(**fill) if isinstance(v, str) else v) for k, v in f.items()}
        kw, _, note = r["conf"].partition(" ")  # confidence column holds the bare keyword; the reason goes to impact
        assert kw in ("CONFIRMED", "PROBABLE", "UNCONFIRMED", "DISPROVEN", "ALREADY_FIXED"), r["id"]
        if note:
            note = note[1:-1] if note.startswith("(") and note.endswith(")") else note
            r["imp"] += ". Confidence " + kw + " " + note
        r["conf"] = kw
        rows.append([r["id"], r["severity"], r["cls"], r["title"], SRC, r["hyp"], r["pre"], r["ev"], r["imp"], r["conf"],
                     r["status"], r["nxt"]])
    with open(f"{out}/FINDINGS.tsv", "w") as t, open(f"{out}/FINDINGS.jsonl", "w") as j:
        t.write("\t".join(H) + "\n")
        for r in rows:
            assert all("\t" not in x and "\n" not in x and "{" not in x for x in r), r[0]
            t.write("\t".join(r) + "\n")
            j.write(json.dumps(dict(zip(H, r))) + "\n")


if __name__ == "__main__":
    fill = json.load(open(sys.argv[2]))
    write(sys.argv[1], fill)
