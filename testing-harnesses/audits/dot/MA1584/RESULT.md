# MA1584: one pass for two journal-prefix proofs in the same block

DF73/74 baseline, local file-backed isolated hash stage. With both
proof offsets in the same final block, take the first SHA-256 digest
without resetting the hasher, then continue to the current offset.
Retain the prior whole-block hashes. Keep the normal path for two
different blocks or an already block-aligned previous cursor.

Five interleaved pairs, four proof comparisons per arm/pair/lane.
All 160 current/previous proof pairs are exact. These are measurements
of logical bytes returned by a local file, not device cache misses.

| Scenario | Bytes read stock -> fused per four checks |
|---|---:|
| Small unsealed prefix | 10,764 -> 6,656 |
| Nearly full 16 MiB block | 134,202,128 -> 67,106,064 |
| After full-block reuse | 25,168,040 -> 12,584,596 |
| Cross-block fallback | 33,553,844 -> 33,553,844 |

Near-full and after-reuse CPU approximately halves in this isolated
stage. The public cursor also opens the store and checks a frame
boundary; neither has been removed or priced by this test. Use the
existing seal-aware path when the final block intersects the sealed
history. Advance only after end-to-end append/checkpoint/close checks.
