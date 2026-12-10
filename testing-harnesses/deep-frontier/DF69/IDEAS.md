# DF69 ideas and negatives

| id | observation | status | next |
|---|---|---|---|
| D69-N | Namespace find+set is now the largest replay cost (≈19% + map growth); a checkpointed open spends ≈3.2 µs per suffix frame (vs 0.9 µs in full replay) because each apply reads/decodes a V4 page to learn `existed`. | HANDOFF namespace batch | Batch suffix keys per page, or defer `existed` counting to `endBulk`; namespace representation is outside DF69. |
| D69-D | DELETE v2 is JSON in every journal: key, digest hex and archived strings are still materialised (≈12% of replay). | NOT DONE (format) | A compact DELETE frame like ZJP1 would remove it; needs a format marker and compatibility qualification. |
| D69-S | Sealed history (DF40) is verified in full by `newJournalLog` and then read again by the scan: two passes over sealed bytes per open. | NOT MEASURED | Fold the segment digest into the scan pass, discarding applied state on mismatch; needs seal-specific fault tests. |
| D69-P | Checkpoint adoption hashes the whole journal prefix (≈3.6 ms / 6.8 MB, one 16 MiB block per worker) while the body is verified. | KEPT | Necessary proof; already overlapped. Parallelism only helps past 16 MiB. |
| D69-J | JSON PUT v2 keeps `manifest_sha256` as a hex string in the payload struct, then decodes it. | NOT DONE | Small; would need a side channel in the shared payload struct. |
| D69-G | GC is ≈15% of replay; `openGCPercent` already raises GOGC during open. Fewer allocations (−58%) are the realised lever. | CLOSED | — |
| Q60-1 | Heap fault ("found pointer to free object", elemsize 48, or SIGSEGV) in the repack crash-point test reproduces on base and final at the same GOGC=5 rate; not the locator mmap (disabled: still faults) and not Green Tea GC (`nogreenteagc`: still faults); `-race` clean. | OPEN (pre-existing) | Bisect with `GODEBUG=clobberfree=1`, orphaned packWriter goroutines and pooled buffers. |
