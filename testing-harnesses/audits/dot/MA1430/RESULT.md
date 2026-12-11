# MA1430: scoped prune-aware raw compression screening bundle

Standalone against DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Includes MA1424's lazy compressor construction, MA1428's committed history-prune watermark with sample-mark stamping, and MA1429's cursor to the first budget-deferred raw probe. It also refreshes an estimate when its known all-live/partial status changes. It does **not** claim to invalidate equal-geometry changes from every non-prune root transition.

At a 4 MiB payload cap, the cursor reached all 48 packs by the second call during actual unrelated prune churn; the fixed order in the prior control repeatedly reached 34. Both modes still needed the full budget during churn. Once pruning stopped, the sampler converged to no further payload reads. The candidate keeps the previous downstream stable order and unchanged sample codec, content verification, and pack representation.

The history panel compares the clean bundle with a deliberately fresh stock-estimator reference on the same cloned source; past-mark samples calculated after a committed prune keep the old mark stamp. Existing standalone MA1424 remains available if only the allocation change is wanted; do not stack the two complete diffs. This is a narrow audit candidate, not a claim of benefit for every prune schedule.

Qualification passed: 26 focused normal and 26 race tests, history prune replay and crash boundaries in each, both repack recovery cuts in each, both Linux builds, unchanged producer keys, and zero-fuzz reconstruction SHA-256 `cc8b58d1ae04db3586a0eb2361f981183293cdcfd6658784e5568bc1a7cd35a7`. This was targeted, not full root-suite qualification.
