# MA195: Early Bloom rejection stays a preview
**No engine change.** A four-word early reject preserved every native
filter answer and helped some mostly absent lookups. No tested form
earned a general default across size, level count and hit rate.

- On a single 131K-row level at P2, the size-gated candidate improved
  all-absent scalar lookup from 15.37→13.20 ns/query and the interleaved
  path from 13.78→12.02 ns. The 1%-present lane moved similarly.
- On 1M-row three-level states, the ungated alternative improved
  all-absent scalar lookup 53.06→47.59 ns and interleaved lookup
  50.35→45.13 ns. At 80% present that same shape was approximately flat.
- On the 1M-row single-level controls, the initial ungated and dispatch
  runs were materially slower at 80% hits. A reversed-order recheck put
  ungated scalar / batch back within the two baseline timing ranges.
  The size-gated variant still produced a slower high-hit label. That
  is not a stable gain or proof of a universal regression.
- The compiler declined to inline the incumbent and the new variants;
  the size cutoff does not become free just because it is usually
  predictable. No precise hardware performance-counter attribution is
  made from this host.

The full-digest outcome matched every query, and focused race tests
passed for the size-gated variant with an independently reconstructed
Bloom predicate. All alternatives are preserved as previews. Revisit
an ingest-only or empirically miss-dominated caller if its workload
makes branch behavior stable; do not change other locator lookups.

[Reproduce](REPRODUCE.md).
