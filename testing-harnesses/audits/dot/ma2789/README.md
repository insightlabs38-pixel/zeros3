# MA2789: standalone lazy hot-copy route for reuse

Based on MA2785, with only generic CAS reading changed. The eager
collector remains unmodified for all other callers. Yield live hot
copies in the same level/pack order; try the hot loose chunk before
lower tiers as before, preserving retry, skip, retirement, and
verification. No disk or default policy change on audit/dot.

Pinned stock source: fdb3c553890488ad1c9da2f38c94a96513e60944.
Zero-fuzz reapply yields cd83ec3a38016ff74991bc1662df8bce126735e6.
Official source markers refreshed; producer digests unchanged.

The exact sealed source passed large and cold native fixtures:
3×24,576 requests per run, payload or not-found checked individually.
The cold shape also passed the race detector. Existing mixed pack/loose,
copy fallback, duplicate pack, tier precedence/lifecycle and producer
controls passed normally and under race, plus both Linux builds.
These single-arm runs qualify correctness, not speed. Use MA2785
for the directional paired point-read data; no claim beyond that
workload and no general S3 performance recommendation.
