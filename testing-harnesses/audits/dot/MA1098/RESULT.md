# MA1098: compact typed ranges pay under the same shared budget

At the same existing 4 MiB shared cache limit, full typed memo entries fail the unchanged 1 MiB per-object eligibility cap for both wide roots. A compact validated plan rehydrates only overlapping segments/dictionaries. No full typed array is kept on hits. Fresh reads, explicit layout sidecar roundtrips, and a four-worker Brotli/V2 control retained byte and fetch identity. All three focused and race tests passed, including 768 signed range requests plus independent deep verification.

- One wide root: 31/32 compact hits and ~0.755 MB derived charge. All three signed range samples cut process CPU ~73–75% and allocated bytes ~71–72% versus uncached.
- Four-object mix: 28/32 compact hits and ~1.58 MB typed / 2.96 MB total charged. Excluding one unchanged CPU outlier, signed process CPU fell 24–40%; allocation was 44–46% lower across all three batches. Full memo could not admit the two large roots even though the overall cache still had space.
- No change in format or generic cache limits, and no WAN latency claim. This study still parses a full plan on a miss before compacting it. MA1099 tests a compact parse directly and MA1100 probes concurrent cold fills. Keep this as an experiment rather than a default.
