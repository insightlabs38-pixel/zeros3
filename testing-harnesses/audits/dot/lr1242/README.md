# LR1242: shrink locked scan work without trusting stale retire eligibility

Primary full texts:
- [CakeMask, FAST ’27 prepublication, §3.3](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-yan.pdf):
  the atomic file-list snapshot and the independent durability/frontier
  rules protect different facts when moving deletion marks to a bitmap.
- [ScaleLFS, FAST ’25, §§4.5–4.7](https://www.usenix.org/system/files/fast25-ha.pdf):
  early victim selection may tolerate stale cost; safe I/O and crash
  consistency need their own synchronization.
- [HATS, FAST ’26, §§3–4](https://www.usenix.org/system/files/fast26-ren.pdf):
  interference is a foreground-plus-maintenance property, not a
  microbenchmark elapsed-time result. Use paced signed concurrency
  before claiming a production tail improvement.

Transfer to ZeroS3: an immutable pack snapshot is evidence about ordinal
geometry, not about the mutable retirement map. The stock code already
checks both under locks. Publishing an identical pack calls retire.cancel
while withPackF can return the same snapshot for a still-live pack.
Never equate unchanged snapshot identity with unchanged retire authority.

`node lr1242/model.mjs` enumerates 3,145,728 tiny schedules, including
cross-tier identity, duplicate ordinals, already-gone entries, two events
(changing snapshot or ledger, neither, or both), and three geometries.

| Plan commit guard | Differences from locked scan |
|---|---:|
| Snapshot identity only, cached initial ledger | 405,504 (99,584 with extra ordinals hidden) |
| Fresh ledger only, stale geometry | 523,530 |
| Snapshot match and fresh ledger; locked fallback on geometry change | 0 |

A minimal adverse case: plan includes hot/A, a publication cancels its
entry without changing the layout snapshot, then the stale plan would
still hide ordinal 0. The locked scan leaves it visible. Dates, operation
mix and fallback rate are synthetic; no stock bug or latency claim.
Over 1.9 million schedules deliberately exercised geometry fallback,
so a larger snapshot plan should only be explored if native profiling
shows lock hold time material and observed churn low. Start with
[MA5024](../ma5024/PLAN.md), the smaller in-lock exact membership path.
