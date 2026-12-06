# MA202: Account for ext4 cache allocation, not logical valid bytes

LR133 found both sparse allocation overhead and retained physical blocks
after trailer-only invalidation. Test a format-preserving file-allocated-
bytes receipt plus conservative write reservation under the cache lock.
Keep in-flight writes out of eviction selection and do not subtract on
invalidation. Avoid allocating when invalidating a missing trailer. Test
the atomic reservation against multiple writers/files and concurrent
invalidation, true capacity after fsync, native warm restart and cache
reads. Price extra stat cost and admission headroom. Do not claim strict
cross-filesystem physical bounds without receipts.
