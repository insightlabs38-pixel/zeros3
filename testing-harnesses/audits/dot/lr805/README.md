# LR805: retirement ordinals without perturbing readers

[CakeMask (FAST 2027 prepublication)](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-yan.pdf),
§§3.4–3.5, separates settled visibility bits from recent transactional
changes and promotes only the ones that all admissible readers see.
[Iceberg's deletion vectors](https://iceberg.apache.org/spec/#deletion-vectors)
bind deleted positions to a particular data-file identity and snapshot.
Do not carry over their benchmark results or data models: ZeroS3
already has an immutable pack snapshot with a compact retirement bitmap,
stable pack ordinals, per-root liveness, and old-reader protection.

On the pinned code, leave `isGone`, read semantics, the published state
and existing consistency gates alone. Focus instead on `maintSwap`'s
retirement commit region: for each still-condemned pack it searches the
entire descriptor array under existing locks. With a handful of packs
the current direct checks can be cheaper than hashing. At large counts,
invert the membership test: build the still-condemned set keyed by
**tier + physical pack ID**, then visit the array once, preserving any
duplicates, surviving tiers and already-retired bits. Keep the locks and
publication order unchanged; don't mistake the test-only digest retirement
hook for production pack visibility.

The included model verifies identical new ordinal marks under copies,
reopened old retirement, a republished target, and empty plans. On the
65,536-descriptor/128-planned case it counts 5.57 million vs 65,536
descriptor visits. This does not price hashing, byte comparisons, lock
latency, or physical bytes. Next measure a small-plan control and the
cross-over in Go, then native concurrent read/retire with true pack
snapshots. Do not change the bitmap format or merge until measured.

Native follow-up: [MA2826](../ma2826/README.md) makes the cost of hashing
visible at small plans. [MA2828](../ma2828/README.md) uses a tier-local
list once per descriptor and performs better through the middle of the
tested range. Neither changes stored visibility. The separately observed
empty-swap invariant in [MA2829](../ma2829/PLAN.md) is a control-flow issue,
not a justification for a new bitmap representation.
