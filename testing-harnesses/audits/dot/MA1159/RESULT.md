# MA1159: correct prefetch counters with no clear signed-path cost

One current-source diagnostic build, six paired warm and engine-cache-purged arms, 768 exact signed authority ranges each in ordinary and race. No authority fallback and deep Verify passed. Warm backing packs, not cold device. Candidate is owner-only miss accounting; no lazy channel or piece-map change.

- Ordinary purged misses fell from **553–581 to 405–413** across paired cohorts with zero shared hits in both modes. Do not describe this as improved cache hit rate: these are corrected counters for the same requested bytes, not additional cached data. Warm hit/miss and worker counts match in every pair; cold worker counts vary slightly.
- Ordinary CPU ratio median and paired range: warm **1.000× (0.527–1.295)**; purged **0.968× (0.868–1.142)**. Allocated bytes remain near parity (median 1.000× warm, 0.999× purged). Race timing is noisier and also crosses parity. No stable throughput claim or broad no-regression claim outside these fixtures.
- Advance standalone qualification MA1161 based on the verified counter correction and lack of a clear cost on these probes. This benchmark's repeatable correctness and MA1158's direct control matter more than the timing medians.
