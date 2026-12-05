# F20: long-lived analytical reuse and semantic cache economics

**Verdict: COMPLETE.** Source pin `a87a40f` (DF39 close); audit branch `audit/df-f7-f14`, this directory only; no
writes to research/next, main or audit/dot. Engine changes only as research patches (`patches/`, checked on a87a40f).

## Answer
How long does the engine's analytical work (the DF24 plan cache) stay useful, and what does its identity cost?
Within one executable it pays well: optimize CPU 0.23x of cache-off on dev and 0.19x on the holdout, identical plans
at every epoch, every lane exact. Its life ends at any new executable, including a same-commit rebuild in another
path and a doc-only commit (F20-001); `-trimpath -buildvcs=false` removes both at no engine cost (F20-002). A
semantic producer identity (static closure digest + toolchain) keeps it across commits outside the producers:
upgrade-schedule optimize CPU 0.75x (dev) and 0.78x (holdout) of executable identity, exact (F20-003). Its safety
comes from a build-time digest guard, not the canary, which fires only after stale hits are served (F20-006).

Across the 15 real release upgrades DF24 to DF39, **no cached analysis changed for an unchanged key at 13 of them**
(20,726 comparisons, 0 differ), yet executable identity discarded the whole cache at all 15 and the closure digest
changed at every release it can read (F20-004). The two that changed keys appended default-false policy switches
to the keyed list. The lead is output-based identity with a golden CI check (F20-I021, F20-I022).

Under a byte budget the cache refuses new entries when full, so it keeps cheap entries and drops delta options,
which carry most of its value (F20-008). Research patch 4 (evict lower-value kinds first) passed its frozen test:
optimize CPU excess over unbounded fell to 0.50x of the engine rule's at 8 MiB and 0.32x at 16 MiB, exact.

A rollback is cold because complete passes evict the previous generation; keeping unused entries makes it warm at
2-7x the cache bytes (F20-007). Keeping pruned versions buys nothing on in-order histories (F20-009). Poisoned
entries never changed stored data; a valid frame proves integrity, not provenance (F20-013).

## Holdout (H1-H9 frozen and pushed before the fetch)
All nine PASS: executable identity loses at least half the saving at every upgrade (H1), semantic identity keeps
it (H2) and drops it at a real producer change (H3), 0 canary false alarms (H4), the mutant trips the canary and
purges (H5), retention warms the rollback (H6), reproducible flags keep rebuilds warm (H7), every lane exact (H8),
no-prune gains nothing (H9). `raw/holdout/holdout-verdicts.tsv`.

## Severe findings
None new from F20. F8-002 HIGH (a restored store copy reads acknowledged objects as missing) is carried (F20-H07).

## F21 gate
**GO, narrow and falsification first** (`F21_GATE.md`): a disposable reservoir of pruned natural bases for
maintenance-line arrivals in multi-line release histories (keep-last-2 removes the natural base of 132 of 3,673
npm releases, 97 of them in five packages). Step 1 compares natural against best-live bases; stop if under 1%.

## Files
DECISIONS.md (decision table, gap to production); FINDINGS.tsv/.jsonl (F20-001..013); HANDOFF.tsv/.jsonl
(F20-H01..H08); IDEAS.md (F20-I001..I023); ARTIFACTS.tsv; LIFETIME.tsv/.jsonl; HOLDOUT.md; F21_GATE.md;
RECONCILIATION.md, METHOD.md, REPRODUCE.md, STATE.md; code/; patches/; raw/; MANIFEST.tsv.

## Limits
One 4 vCPU host, one run per lane (dev no-upgrade lanes differ by 2.8%, two 8 MiB controls by 13%); patch 4 has no
holdout run; the research patches add no tests and met only the 15 plan-cache tests (`raw/tests/`); X1 used one
input snapshot.
