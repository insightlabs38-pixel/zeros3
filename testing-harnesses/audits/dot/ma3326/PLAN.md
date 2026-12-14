# MA3326: Price precise cache purge using only retired candidates

A sparse prune presently indexes the manifest digest of every
surviving version to decide which few removed manifests are
still referenced. Check ≤8 removed digests directly and compare
an inverted membership map (only removed digests). Keep original
order, repeats, all-zero wholesale sentinel, fail-closed current
root handling, both cache modes, and restore/alias behavior.
Test growing candidate counts, overlapping and no-hit histories.
No new persistent metadata and no proposed default before results.
