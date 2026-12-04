# F18: unexplored frontier discovery

**Verdict: COMPLETE.** Source pin `48f26a3` (DF31 close); audit branch `audit/df-f7-f14`, this directory only; no writes
to research/next or main. Engine changes are patches against 48f26a3 (default off for research flags) in `patches/`.

## Answer
The principal question was whether offline optimize's large first-pass CPU (DF28: ~100x restic's backup) buys its
bytes efficiently. **Most of that CPU was not planning at all:** the CLI's 192 MiB soft memory limit sits below the
optimizer's live heap, so the collector runs continuously. An 18-line patch that lets the limit follow the live heap
gives identical plans and bytes at 5.4-5.8x less optimize CPU (frozen holdout H-1/H-2: 343.6 -> 63.1 CPU-s; F18-001).
The remaining planning work cannot be cut by choosing one cheap base per object: that keeps 63-82% of the byte
reduction, not >= 90% (H-A refuted on both splits, F18-003). Where the bytes are left on the table is in **which
plans the optimizer can see**: discovery never offers a version its key's forced root (the newest, kept as CDC under `-order newest`), so a hub version stays a second root. One extra candidate per version cuts the first holdout's store by 1.58% (one family 29%) at 1.08x optimize CPU and passed a rule frozen before a second split was fetched (three-js -3.8%, no family worse; F18-010). A bounded extra search start finds plans the local search misses in 2 of 12 version families (esb-elf -3.9%) but failed both frozen holdouts as a general gain (F18-004).

## What the measurements say
- **CPU:** the soft limit costs 5.4-5.8x optimize CPU at identical plans; trial-encoding one locality instead of three
  runs at 0.6x CPU but costs +0.53% bytes on the holdout (rule <= 0.5%: FAIL); the estimate-chosen locality passes
  narrowly at 0.80x (F18-001, F18-002). One cheap base per object keeps 63-82% of the reduction: the estimate prices
  the matcher's program, not the encoder's output (F18-003).
- **Architecture:** newest-anchored same-key bases alone keep the default's bytes on whole stores (99.4%; -0.22%) but
  lose 31% on one family; an exact pairwise chain model is not the engine's objective (F18-005, F18-008). Write-time
  reverse deltas remain a model-level alternative.
- **Controls:** the optimized store is 0.65-0.73x restic, but version families are 1.2-3.2x a zstd `--patch-from`
  chain; roots alone are 1.41x whole-file zstd yet 1.13x zstd on independent 64 KiB blocks, so the root pays mostly
  for coding each CDC chunk on its own (F18-009; chained root records are the next experiment).

## Severe findings
- **F18-006 HIGH (recheck of F8-002): still reproduces at 48f26a3.** A filesystem copy of a remote-tier store restored
  after the original's prune and remote collect reads 2 of 6 acknowledged objects as missing. Owner decision pending.
- F14-001 and F8-001 (CRITICAL, remote collect deleting live data) are fixed: every reproducer variant refuses and
  deletes nothing (F18-007).

## Files
DECISIONS.md (decision table, alternatives, production gap); FINDINGS.tsv/.jsonl (F18-001..010); IDEAS.md
(F18-I001..I017); FRONTIER_INDEX.md and FRONTIER_QUEUE.tsv (F15-F18 frontier, ranked); HOLDOUT.md (both frozen
holdouts and their rules); RECONCILIATION.md, METHOD.md, REPRODUCE.md, STATE.md; patches/ (adaptive soft limit,
research hooks and gates); code/ (harnesses, analyses, engine-side research files); raw/ (receipts); MANIFEST.tsv.

## Limits
One 4 vCPU host; stores of 150-192 MB logical; the second holdout has per-family stores only (five families, 34 MB); optimize CPU is one run per lane (about +-5% noise; overlaps recorded in STATE.md); write-time deltas and chained root records exist as model and control evidence only; no real cloud, media, concurrency or crash testing.
