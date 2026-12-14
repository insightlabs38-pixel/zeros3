# MA3003 · Early exact dedup shrinks a shared export plan

On the real libarchive releases, 19,032 chunk occurrences
reduced to 393 distinct rows. Keeping exact repeats out before
the final sort reduced planned-operation allocation from
8.33 to 6.00 MB (0.720×) and CPU and wall to 0.640×, all
six pairs. A/A CPU was 1.046×. Small and mostly-unique controls
did not establish dependable speedups; the mostly unique arm
passed through the sampler without entering the map.

All 54 native plans matched entirely; all 18 full/delta/
changes-only exports matched both hashes and reports. The
65,536-entry map handoff preserved 65,538 unique results and
the real occurrence cap. Canonical cross-store roundtrip and
writer failure checks passed. This does not measure end-to-end
export acceleration. LR833 found periodic fixed-stride
misclassification; MA3005 tests a stronger selector before
qualifying a clean patch.
