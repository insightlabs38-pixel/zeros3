# MA3000 · Reuse bounded descriptor hash scratch

Each memoized snapshot currently allocates a separate 256 KiB
buffer to hash its descriptor. Test reusing one lazily allocated
buffer across descriptors, with the page-hash slice bounded to
its original 64 KiB+1. Compare with page-only reuse on paged and
legacy catalogs. Confirm matching hashes, byte counts, errors,
damaged-page reports and signed reachability. No extra retained
memo memory or skipped verification.
