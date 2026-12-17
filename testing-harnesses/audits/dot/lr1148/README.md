# LR1148: small-pack coalescing trades local blocks for survivor retention

[TapeOBS, FAST 2026](https://www.usenix.org/system/files/fast26-wang.pdf#page=6)
reclaims at its erasure-coded partition granularity by rewriting valid objects.
[DOGI, FAST 2026](https://www.usenix.org/conference/fast26/presentation/kim-jeeyun)
shows why separating invalidation times matters in a log-based design.
[MINOS, FAST 2027 accepted abstract](https://www.usenix.org/conference/fast27/spring-accepted-papers)
also targets invalidation prediction. Neither their storage costs nor their
predictions transfer to ZeroS3's current root representation.

For equal-size payloads with independent survivor probability p, a packed
group of n retains all its payload until all roots expire. Before any
rewrite its expected retained fraction is 1-(1-p)^n. Perfectly shared fate
retains fraction p regardless of grouping; the two extremes should be
separate native holdouts. The optional mixture weight here is a scenario,
not an estimate of correlation. [Model](model.js): 192 enumerated controls.

At p=5%, fan-in four retains 18.55% versus 5% for separately reclaimable
units (3.71×); fan-in 32 retains 80.63% (16.13×). At perfect shared fate
both retain 5%. Ignore trailers, local allocation and actual rewrite
policy in these numbers. There is no empirical ZeroS3 probability here.

[MA4676](../ma4676/README.md) measures local blocks and overlap on scratch
packs. [MA4692](../ma4692/PLAN.md) prices the observed immutable remote
unit using live same/distinct roots. Do not treat a "shared" sentinel as
proof of identical cohorts. Even identical *current* owners can diverge
on later overwrites, so test physical collection after a held-out
retention trace before selecting a policy.
