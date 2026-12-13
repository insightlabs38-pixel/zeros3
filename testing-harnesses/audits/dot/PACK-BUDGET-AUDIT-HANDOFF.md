# Pack maintenance and retention audit

## Production-shape bookkeeping candidates

- [MA2719](ma2719/README.md) preserves stable source-pack ranking
  under a small count quota. Physical 270-pack dry/apply selection
  and reopened survivor bytes are exact; wide isolated rank time
  falls from about 53 to 2 ms at 32,768 candidates and limit 64.

- [MA2720](ma2720/README.md) copies indices rather than pack descriptors
  into consolidation tier shortlists. Exact report and selected bytes;
  a 32,768-pack control roughly halves allocation. This patch does not
  adjust the threshold or choose new packs. A direct exact-sized
  destination ablation is separate.

- [MA2721](ma2721/README.md) preserves seeded sample positions with a
  bitmap and sparse cumulative offsets. Large dense cases allocate
  49.2 KB instead of 1.868 MB. Small timing is mixed; this does not
  change the estimated compression policy or actual encoded bytes.
  Dedicated on-disk normal/race controls matched exact estimates,
  error behavior and byte limits.

- [MA2723](ma2723/README.md) reserves exact output positions and
  improves the wide consolidation fixture beyond MA2720. Independent
  process pairs resolved the all-large timing: direct was faster in all
  nine pairs, and the mixed-tier apply and reopen checks passed.
  Select direct output for the next composite.

- [MA2726](ma2726/README.md) uses capped views of finalized candidates
  rather than copying each batch; 24 staged wire pairs match and
  seven focused/seven race groups passed. The one-million-record
  planner fixture drops 163 MB of allocation to 59 KB. The in-place
  carry filter also matched its oracle and allocates no new rows. A
  physical paired full-repack comparison is separate.

## Placement and policy are separate

- [LR802](lr802/README.md): paying for extra open heads can favor a
  retention policy in the model. Equal-head-budget trials and
  ordinary-history controls are required.
- [LR803](lr803/README.md): ZeroS3-native encoded record prices on curl
  and independent libarchive releases show gains for some archive
  layouts and higher write/space costs for several file-tree layouts.
  Later pins do not dominate FIFO in matched-cap controls.
- [LR805](lr805/README.md): causal novelty gates avoid the late-alias
  regressions but lose wins or retain expensive tree behavior.
- [LR806](lr806/README.md): exact per-epoch victim selection changes
  only six decisions out of 411 in these priced traces. Keep current
  defaults rather than generalizing from small copy-budget gains.

- [LR804](lr804/README.md) checks final layouts as real ext4 pack
  files. Two archive inputs saved 9.3% and 3.3% allocated pack
  blocks, while the libarchive member tree used 4.5% more, touched
  three more packs, and still reconstructed all 4,803 files.
  Earlier rewrite costs are still modeled. Do not assume pinning
  alone selects a favorable policy.

Neither modeled pack length nor record footprint is a claim about
allocated filesystem blocks or remote request latency.

- [MA2724](ma2724/README.md) measures the incumbent dry-run estimator.
  Stored aggregate size predicts one output where logical or tier
  batching writes four or three; a healthy outside copy can make
  one predicted write unnecessary. Reopen preserves every survivor.
  Run an actual physical holdout instead of treating the cheap
  estimate as a staging guarantee.

- [MA2728](ma2728/README.md) confirms MA2726 in physical repack:
  about 14 MB less allocated on each worker-count lane, stable
  elapsed/CPU, identical five output packs and 32,768 survivors
  rehashed on every reopen. The large isolated batching ratio is
  not a whole-repack speedup.

- [MA2729](ma2729/README.md): exact owner-base four-patch composite,
  15 focused checks, nine race checks and both Linux builds.
  [MA2732](ma2732/README.md) verified exact reports and packs across 72 runs,
  but serial raw pricing missed the performance gate (9.6% elapsed
  and 9.4% CPU slower in five of six pairs). Do not land the bundle
  as-is. Preserve and qualify its independent changes.
- [MA2730](ma2730/README.md): keep-unchanged shape preflight reuses
  the carry index but still verifies actual encoded bytes and pack
  identity. Isolated 32K-record run dropped ~2.39 MB of allocation;
  no full-repack throughput claim, not part of MA2729.
- [MA2734](ma2734/README.md) removes repeated identical-output identity
  scans and suffix copies before the existing readback gate. Real
  apply preserved 14 identical packs, replaced 14 changed packs and
  reopened all 56 exact payloads; isolated speedup is not a whole-pass claim.
- [LR807](lr807/README.md) confirms raw-repack staging on eight native
  release-derived cases. The current aggregate estimator can understate
  compressed-to-raw staging by 3–5×. Per-tier index and optional exact
  outside-copy verification predict synced file bytes in scope; do not
  conflate that with filesystem allocation or promise a general budget.
- [MA2735](ma2735/README.md) changes large online swap bookkeeping
  from repeated locator scans to one pass. 700 exact transitions,
  seven focused and seven race controls; native pass retires 66 packs
  and deep-verifies reopen. Isolated 65K/2K 662→2.84 ms, not a
  foreground p99 claim. Independent of MA2729.
- [MA2736](ma2736/README.md) reproduced all 144 raw-pricing reports
  in one diagnostic binary but could not attribute the deployed
  serial slowdown. The old/old timing difference matches the apparent
  small-sampler gain. Keep the bundle unselected.
- [MA2737](ma2737/README.md) held online staging to 160 KiB on two
  stores. Unbounded input repeatedly deferred atomically; existing
  source count and source byte limits made the pass converge with
  exact retained bytes. The byte limit's pass count and consolidation
  effects depended on source compression. No engine policy change.
- [MA2738](ma2738/README.md) scans a smaller exact candidate set for
  ordinary new pack publication using a transient 64 KiB identity
  hint at 65K records. Proven no false negatives and 2,080 native
  pack reopens; synchronous prefix construction and actual write
  timing remain a separate gate (MA2740).
- [LR809](lr809/README.md) corrected LR808's graded-worker coverage:
  eight actual two-worker windows in each light run, exact outputs,
  but only four of six paired wall wins met the threshold. Keep
  the stock optional fan-out policy.
- [MA2739](ma2739/README.md) repeated the stage bound at 96 KiB.
  The compressed input lane safely deferred at 128 KiB input and
  converged at 64 KiB with every retained object intact.
- [MA2740](ma2740/README.md) confirms MA2738 through real pack writes:
  on an 8,192-pack base, 39% lower paired wall, 33% lower CPU and
  25% lower per-publication p95, all six better. Inventories and
  reopened bytes exact. Small control did not fail; first/max
  timings motivate isolating cold hint construction.
- [LR810](lr810/README.md) cut destination directory syncs from 96
  to 1–3 in a native isolated namespace test, but saved only
  about 0.22–0.24 ms per cohort on this ext4 fixture. No new
  production publication protocol or power-loss claim.
- [MA2741](ma2741/README.md) qualifies an outside-lock prefix builder
  experimentally: 576 new concurrent writes/duplicates and all exact
  reopens at 8K, eight focused and eight race groups. Use MA2742
  to judge lock tails; not part of the MA2738 standalone claim.
- [MA2742](ma2742/README.md): outside-lock builds lowered p95
  lock wait for four writers but not the required held-p99 or
  whole publication time, and repeated more hint builds.
  Keep the simpler measured MA2738 patch.
