# F31 post-hoc addendum (drafted during training, final before any post-hoc or held-out run)

Why: in training, the frozen MEM2 ledger passed its own bounds but is a trade-off (`raw/verdicts_training.md`):
it lends idle nominal budget to the caches (hard cap 4x nominal while roomy), which raised RSS on R3-300 opt
(709 vs 524 MiB) and live heap on MT-300 verifydeep (1.51x); under the 400 MiB cgroup the extra heap displaces
page cache and pressure-driven cache cuts line up with 200-480 ms read stalls (MT-300 maint, read p99 1.20,
pooled 3.54). MEM2's frozen verdict stands as recorded.

## Post-hoc arm MEM3 (`ZEROS3_F31_MEM=3`, labelled post-hoc everywhere)
Same ledger, accounts and pressure signal as MEM2, three differences only:
1. never lend: each cache's hard cap is its incumbent budget at all times;
2. no marginal-benefit share shifting between the two caches (ghost hits are still measured and reported);
3. as MEM2: planning-source caches sized min(incumbent, GOMEMLIMIT/8) (floor 24 MiB) and scaled by
   pressure^2; windowed pools get the remainder.
Source change vs the frozen diff: 4 conditions (`mode == 2` -> `mode >= 2` / `mode == 3`) plus gofmt of one
struct comment; modes 0-2 are byte-for-byte the same logic. Binary `zeros3lab` rebuilt from that tree and
swapped in after the training queue finished; INC/GOV/MEM2 behaviour is unchanged by the rebuild.
Test: `TestF31MemGovMode3NoLending` (grants never above incumbent; unpressured caps stay at incumbent).

## Post-hoc decision for MEM3 (same bounds as MEM2, labelled post-hoc, confirmatory only on held-out)
Training cells (seeds 1-3, mix W; ratios against the training INC medians): MT-300 opt live-peak ratio
<= 0.80, read-p99 <= 1.10, slice-time <= 1.25; R3-300 opt read-p99 <= 1.10; additionally reported:
MT-300 maint and MT-300 verifydeep read-p99 (no bound, regression check).
Held-out (mix H, seeds 101-103, MT-300 opt, against INC on H): same three bounds.

## Held-out plan (`code/plan_heldout.txt`, run exactly once)
INC and GOV on H x {R3-600, Q15-150} x {verifydeep, opt}; INC and MEM2 on H x MT-300 opt; seeds 101-103.
GOV failed its training rule, so its held-out runs are descriptive (the frontier under a workload shift),
not a confirmation; MEM2 held-out is the frozen confirmation step.
Post-hoc plan: `code/plan_posthoc.txt`. Scale curve (`code/plan_scale.txt`) and multi-store
(`code/plan_multi.txt`) are descriptive: no decision rule.

## Post-hoc arm PLIM (added 10:25Z, before any PLIM run; labelled post-hoc)
The smallest engine change that isolates the ledger's one plausible win: `planSrcLimitCap` bounds the optimizer's
decoded-source cache by GOMEMLIMIT/8 (floor 24 MiB), as verify already sizes its reuse budget (DF87); no ledger,
no governor. Exact engine patch: `patches/df94-plan-source-limit.diff` (pin-relative, 3 call sites); lab binary
`zeros3lab.plim` = the lab tree plus that patch. Tests: `TestDF94PlanSrcLimitCap`, `TestDF94PlanSrcLimitOutcomeExact`
(identical optimize outcome with and without the cap; the capped arm was checked to evict: 63 vs 51 evictions).
Decision (same bounds as MEM2/MEM3 on MT-300 opt): live-peak ratio <= 0.80, read-p99 <= 1.10, slice-time <= 1.25
on training seeds 1-3 against training INC, then on held-out H seeds 101-103 against H INC.
Without GOMEMLIMIT the patch is a no-op by construction (not run).
Plan: `code/plan_plim.txt`, run by `code/queue3.sh` (adds the per-arm binary choice `ZBIN` to `run1.sh`).
