# MA4500: pack rewrite cost varies widely after identical pruning
For every ordinary CDC fixture, clone the same closed post-prune state independently before the three compressed repack thresholds. Check exact signed reopen and deep Verify for all 18 clones, ordinary/race. Allocation and copy counters match.

- Vortex scattered edits: the 50%-live threshold recovers 1,654,784 allocated bytes, writing only 7,187 pack bytes. At 95%, another 4,096 allocated bytes are recovered with 941 more written bytes.
- Parquet scattered edits: 50% selects nothing. At 95%, recovery is 1,028,096 allocated bytes at 2,534,259 pack bytes written.
- Parquet append: 95% writes 1,921 pack bytes without saving an allocated block. Full 100% writes 3,489,580 bytes to recover 73,728 allocated bytes.
- Vortex append: 95% writes 1,057 pack bytes without saving an allocated block; most reclaim was already achieved by ordinary GC. No unnecessary wider rewrite is recommended.
- One-field edits: 50% avoids all rewrites; 95% requires 3,364,865 bytes for 196,608 allocated bytes recovered in Parquet, and 1,507,076 for 159,744 recovered in Vortex.

These are actual ext4 fixture counters, with intentionally compressed repack, not elapsed-time or workload prevalence. Physical reclamation and bytes rewritten must both drive a selection. No default changed.
