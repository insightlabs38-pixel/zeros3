# Sparse history-prune retirement planning

A narrow prune used to build a digest map of every surviving version. One requested removal now checks its digest directly. When the actual number of removed rows is at most one quarter of the surviving rows (at most about 20% of total history), membership is tracked only for the digests being removed. The original survivor-map path still handles dense removals. The current root, restored or shared manifests, duplicate entries, and the conservative whole-cache purge on an unreadable current root retain their original behavior.

On a store with 2,048 retained versions reopened from a checkpoint, planning one or four removals reduced about 1.05 MB to 0.73 MB allocated, with median planning time 0.91–0.93 ms to 0.70 ms. Both shapes beat both flanks in all three main brackets. At 10% removal, allocation fell 1.05→0.76 MB and planning time 0.97→0.80 ms (3/3). At the ~20% boundary, allocation fell 0.93→0.79 MB and time 0.93→0.84 ms (2/3). The existing dense path had unchanged allocation; a separate six-round core-pinned, counterbalanced control put dense time medians within 3.1% of stock despite broad individual noise. These are planner measurements, not end-to-end fsync latency.

Actual ext4 clones pruned 1, 4, and 1,024 versions. Journal bytes, reopened survivor identities and bodies, and signed retained-version hit/miss checks matched the stock branches. The 100,000-input membership model checks ordered results including shared digests, repeat removals and purge sentinel, but is not a substitute for the real store test.

- [Reproduction and receipts](prune-membership-reproduction/README.md)

13 focused top-level tests passed ordinarily and under race, without skips, including interrupted publication, precise cache retirement and crash-boundary tests. The actual journal and reopen receipts matched stock in both lanes. Linux amd64/arm64, producer stamp, all source-map anchors, and an independent byte-exact 20-part replay passed.
