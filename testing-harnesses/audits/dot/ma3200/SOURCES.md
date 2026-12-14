# Why a cache hit counter can miss wasted work

[Strata, OSDI 2026](https://www.usenix.org/conference/osdi26/presentation/xie-zhiqiang)
demonstrates that hierarchical cache layout and a downstream
scheduler must agree on what is available. Its GPU-context results
do not apply to ZeroS3, but motivate measuring work scheduled before
the eventual cache hit.

[Latency-Aware Caching with Delayed Hits, NSDI 2026](https://www.usenix.org/conference/nsdi26/presentation/keren)
distinguishes lookup success from time and repeated work incurred
before the item becomes useful. Here the analogous symptom has
another cause: plan cache presence checks see only loose files,
so a later packed hit can follow avoidable optimizer matching.

The two sites were identified directly in ZeroS3 source. The
experiment routes both advisory predicates while leaving the
authoritative frame decoder unchanged. No scheduler from either
paper was adopted or treated as evidence about ZeroS3's performance.
