# MA2776: exact-owner gate, combined verifier not yet selected

72 native replays with independent exact-owner, sealed extent
runtime code, and the combined inspect-only decoder candidate.
All signed, file and whole report checks matched per fixture.

On the valid default-width history the combination retained its
26% shallow / 31% deep allocation saving, including 13% / 16%
beyond extent alone. Whole-history CPU and wall generally improved.
Normal signed handler timing showed no sustained regression.

The libarchive light whole-verify gate failed: combined paired
wall 1.091× versus exact owner, with six of eight slower although
group verification itself was faster and full allocations were
~1% lower. Extent-only vs owner stayed essentially flat, and
combined vs extent-only was mixed. Preserve the experimental
combination, keep MA2775 selected, and repeat the light controls
with an identical-owner placebo before any promotion.
