# MA2294: bounded non-retaining exact COVER table
For training input at most 128 KiB and small-context budgets, pack the existing hash key, frequency, and reusable record/segment counter into an open-addressed slot. Keys are the original 20-bit hashes, not original words: hash collisions, tie order and original scoring remain unchanged. The table is ephemeral; larger inputs keep the dense path. A reference to a hash never seen during frequency counting contributes zero, including hashes spanning concatenated sample boundaries.

| Lane | Candidate allocated bytes / both stocks | Process CPU / stocks | Outcome |
|---|---:|---:|---|
| One DF83 JSON context | .557 / .557 | .877 / .904 | One identical context |
| Twelve alternating JSON contexts | .551 / .551 | 1.032 / 1.022 | All twelve identical |
| Actual small nginx release files | .194 / .194 | .331 / .399 | Same rejection after training/pricing |

All 54 sequences matched context hashes or rejections. The candidate's allocated bytes fell ~44–45% on JSON and ~81% on real small files; post-GC live heap was the same instead of retaining 4 MiB per owner as in MA2290. In the warm lane CPU moved a few percent against the candidate; the input with no selected context is not a storage win. No default selection. Next test a a smaller initial table with explicit growth and high-uniqueness holdouts, then the full repack path. Reproduce with bash ma2294/run.sh.
