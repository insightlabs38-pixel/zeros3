# Pack maintenance and retention handoff

## Strong standalone candidates

- [MA2743](ma2743/README.md): exact-owner sealed pack-presence hint.
  [MA2740](ma2740/README.md) tested real publication from an 8,192-pack
  store: 39% less elapsed, 33% less CPU and 25% lower per-publication p95,
  all six pairs faster, with exact inventory/reopens. [MA2738](ma2738/README.md)
  explains the immutable negative-only prefix and 64 KiB at 65K rows.
- [MA2735](ma2735/README.md): scan the locator once in large online swaps.
  700 exact transitions, seven focused plus seven race checks; native
  pass retired 66 packs with exact reopened objects. Isolated 65K/2K
  bookkeeping 662→2.84 ms, not a foreground p99 claim.
- [MA2726](ma2726/README.md) / [MA2728](ma2728/README.md): finalized
  batch views and post-probe filtering saved about 14 MB in actual
  full repacks at one/four workers, elapsed/CPU at parity. Five
  identical packs and 32,768 exact reopened survivors per run.
- [MA2719](ma2719/README.md): stable bounded selection. 270-pack
  physical selection/reopen exact; 32,768 candidates / limit 64
  isolated ranking 53→2 ms. [MA2723](ma2723/README.md): exact-sized
  per-tier consolidation beats [MA2720](ma2720/README.md) and won all
  nine repeated all-large pairs, with mixed-tier physical checks.

## Staging and capacity

- [LR807](lr807/README.md): per-tier raw staging proof matched all eight
  native release-derived cases. Current dry-run can understate
  compressed-to-raw staging by 3–5× ([MA2724](ma2724/README.md)).
  Logical staging bytes are not ext4 allocated-block guarantees.
- [MA2737](ma2737/README.md) / [MA2739](ma2739/README.md): existing
  source-count/byte limits made progress at fixed 160/96 KiB staging
  caps where an unbounded pass deferred without changing files. On the
  tighter compressed-source case, 128 KiB input safely deferred and
  64 KiB finished. Not a guarantee for indivisible oversized sources.
- [LR810](lr810/README.md): 96→1–3 real directory syncs saved only
  ~0.22–0.24 ms in an isolated 96-pack ext4 namespace phase. No
  production protocol or power-loss claim.

## Retained experiments, not defaults

- [MA2729](ma2729/README.md) / [MA2732](ma2732/README.md): four-patch
  composite is correctness-qualified but serial raw-pricing wall/CPU
  gate failed on exact physical replay. [MA2736](ma2736/README.md)
  placebo/toggle runs did not isolate the loss. Preserve independent
  patches; don't land the composite as-is.
- [MA2721](ma2721/README.md): seed-exact raw sampler, large allocation
  saving; mixed small timing. [MA2730](ma2730/README.md): avoid an
  extra index load before verified identical preflight. [MA2734](ma2734/README.md):
  batched exact-identity reconciliation; real reuse/replace/reopen
  passed, isolated speed not whole repack speed.
- [MA2741](ma2741/README.md) / [MA2742](ma2742/README.md): outside-lock
  builder matched concurrent reopens and lowered p95 wait, but not
  the required held-p99 or whole time. Keep the simpler prefix hint.
- [LR808](lr808/README.md) / [LR809](lr809/README.md): corrected native
  graded optional-worker coverage under signed reads; four of six
  light timing wins met the threshold, short of five. Keep stock.

## Retention economics

- [LR802](lr802/README.md), [LR803](lr803/README.md), [LR805](lr805/README.md):
  keep the head-budget control; causal lifetime rules don't dominate
  FIFO across archives and trees. [LR806](lr806/README.md) exact victim
  selection changed six of 411 decisions, at most ~31 KB extra reclaimed.
- [LR804](lr804/README.md): final ext4 layouts saved 9.3% and 3.3%
  allocated bytes on two archives but used 4.5% more on the libarchive
  member tree, with three more pack touches. All 4,803 files restored
  exactly. Earlier rewrite costs remain modeled.
