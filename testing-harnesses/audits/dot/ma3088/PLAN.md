# MA3088 · Qualify four shards for the explicit 1 MiB namespace cache

In MA3082, 78,000 signed observations stayed exact across five arms.
At 1 MiB, four shards removed 45/339 warmed clustered HEAD misses at
one/12 clients without a consistent signed p95 regression across
the controls. Do not generalize to a busy default-size cache.

Cleanly switch only the existing explicit 1 MiB budget to four page
cache shards with a contiguous-page permutation. Preserve the same
total cap, LRU, page CRCs, defaults at every other size and all on-disk
bytes. Verify real signed output, actual warmed checked-read counts,
boundaries/config defaults, race, both Linux builds and exact reapply.
This remains independent of the staged LIST portfolio.
