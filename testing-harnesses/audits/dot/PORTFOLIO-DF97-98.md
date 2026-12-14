# DF97/98 audit patch selection

Read-only owner `0fdbf475832f35958a30492e6ac991f73e5df0e1`,
engine `aa73397937384e88f2646b2417ef8ce3327ffb0d`.
[Baseline matches GitHub](ma3259/README.md) and passed the focused
normal/race tests and both Linux builds. Do not concatenate
standalone producer stamps.

| Standalone patch | Proven scope |
| --- | --- |
| [Same-range remote hedge sharing](ma3266/README.md) | One transient flight for an exact pending page cohort, no cache publication. 16 exact readers used one alternate request before original release. Retry policy unchanged. 11 groups per normal/race lane, builds and inverse. |
| [Compact multipart reachability run](ma3268/README.md) | Ordered read-only marking with unchanged current/history/snapshot/part observations and public empty-session visibility. Differential 65k mixed allocation 70.96→21.66 MB. Clean 15 groups per normal/race lane, builds and inverse. |

[MA3271](ma3271/README.md) is the qualified single-stamp patch
when both changes are wanted (17 normal/race groups, both Linux
builds, and exact inverse). Do not stack the standalone stamps. The [retry-limit experiment](ma3265/README.md)
is not part of either. The [per-proof piece-flight trial](ma3270/README.md)
addresses a separate duplicate read and is not promoted here.

[MA3275](ma3275/README.md) corroborates the hedge patch with real
signed offloaded ranges. Stock chunk promotion can split the wire
shapes, so do not extrapolate the same-span result to default traffic.

[MA3276](ma3276/README.md) is a separate, qualified full-body
proof scheduling patch. [MA3293](ma3293/README.md) includes it
with the single-piece pin path under one qualified stamp. Use
MA3293 instead of MA3276 when both are wanted. Neither is
included in MA3271; do not stack stamps.

Earlier patches apply only to their own
[DF95/96 base](PORTFOLIO-DF95-96.md). No production branch was
changed by these audits.

## Experiments to keep separate from the sealed choices

- Remote promotion: [held signed cohort](ma3282/README.md), [unforced
  signed ranges](ma3284/README.md) and [paired repeats](ma3286/CHECKPOINT.md).
  Wire gains depend on concurrent small ranges; serial traffic is
  unchanged. Do not conflate this with hedge retry policy.
- Multipart: [detached mark arena](ma3278/README.md), [counted
  allocation](ma3285/README.md) and [signed capture/model
  checks](lr891/README.md). Allocation and visibility are verified;
  writer latency is a separately scoped decision.
- Defensible proof gains: [4,096 actual pin proofs](ma3279/README.md)
  calibrate the flat planner win; [real append-log prefixes](lr897/README.md)
  and [curl controls](lr895/README.md) delimit when stripe ordering pays.
  Neither overrides the existing verification contract or default.
