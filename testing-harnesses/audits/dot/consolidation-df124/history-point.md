# Persisted archived-version point lookup

A version-specific lookup used to build all history entries under the store mutex. It now validates the entire archived row set, compares compact IDs directly, and only decodes the first matching entry. Mutable and frozen rows still win, including a mutable deletion. Legacy inline IDs, non-UTC archive timestamps, sequence deltas, and complete-payload validation are preserved. Current-version lookup and the full-list decoder are unchanged; no I/O, format, retention, or authentication change.

The test store was committed and reopened, with 8, 256, and 2,048 archived versions on real keys. The raw row scan was 19–22 µs versus 81–90 µs at 256 rows and 163–171 µs versus 630–794 µs at 2,048 rows. Each tested hit position and miss beat both controls in all three brackets. At 2,048 rows allocation fell from about 707 KB per lookup to 504–520 B for hits or 64 B for misses. A separate packed-UUID comparison improved the 2,048-row scan again, from 165–172 µs to 71–81 µs, without moving allocations. These are warmed lookup measurements, not end-to-end signed request latency.

The initial warmed full-list controls varied. A separate prior/final/prior replay had no consistently slower shape (small/medium/wide candidate medians ~3.05/75.6/590 µs versus 3.11/113.9/653 µs); allocations were unchanged. This is a no-regression control, not a full-list speed claim. The GC root scan preserved zero allocations, with similar central estimates and mixed bracket wins. Shared full-reader refactoring was held: its timing did not justify changing the full-list hot path.

- [Reproduce the point and root controls](history-point-reproduction/README.md).
- [Follow-up reading and falsifiers](history-point-reproduction/literature.md).

## Qualification

20 focused top-level tests, no skips, in each ordinary/race lane; both Linux cross-builds, producer stamp and all 55 source-map anchors passed. The CLI smoke ran versions, restore, gc and doctor. The prior/final v1 descriptors and v3 batch were byte-identical after signed requests: nine hits and expected misses. Both actual reopened-history digests matched. Independent 18-part replay reconstructed the exact engine and native test tree.
