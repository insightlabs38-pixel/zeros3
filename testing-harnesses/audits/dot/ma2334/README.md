# MA2334: clean one-location verified span borrowing

Audit-only candidate against DF82/83 0796cc9ed88035b0f0ab2eb330faddd6a65dd936. The regular decoded cache retains its original budget and shard capacity. An offload-feature store with at least 2 MiB configured may retain up to 256 KiB of already verified short remote spans only in idle shard capacity (at most 16 KiB per shard). Whole-chunk admission retains priority and reclaims borrowed entries before releasing that shard lock. Local-only, disabled/small-cache, whole-cache policy and serialization are unchanged. Pack identity, exact interval, namespace authority, expiry and retirement remain bound to each entry; no weaker validation or format.

Five focused passes, three race passes, producer stamp, exact patch reapplication and Linux amd64/arm64 builds. Focused signed checks cover real warmed data, age-out, both purge forms, a stale epoch with the same key reinserted, tagged retirement, same-key overwrite and the unchanged local budget. Separate controlled test proves that a 126 KiB whole entry can reclaim the borrower's space. Clean engine `4c87dfdd813f9e9cb51c17c782e38865424a21ba`. No full suite.

Use instead of (not in combination with) the fixed MA2317 cache. Prototype evidence: MA2325 measured 8–11% less remote traffic in the fixed mixed workloads; MA2327 measured 6–8% less over a four-phase trace, but some first whole waves fetched more after range reuse. Two-choice complexity is excluded. This standalone patch is for integration review; exact clean candidate A/B is MA2337. Optional MA2324 statistics are for the fixed cache only.

Reproduce from the pinned DF82/83 base and MA2328 fixture SHA manifest with `bash ma2334/run.sh`. See generator/test and receipts for exact settings.
