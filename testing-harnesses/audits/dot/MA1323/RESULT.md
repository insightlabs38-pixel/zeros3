# MA1323: checkpoint-backed prune need not instantiate dropped rows

The candidate reads and validates the complete existing history row
with the shared wire cursor. It compares exactly the decoded
version ID, but keeps only digests for removed entries and reifies
the surviving metadata. Overlay and pending rows still use the
same in-memory comparison. No format, journal, or retire semantics
are changed in this test-only experiment.

Seven alternating preparation rounds, four calls each, matched exact
removal count, full survivors, retired ring order, pending count and
wholesale flag. The repeated frame entries included live pending
history lookups on the same key.

| Checkpoint case | Median time, old → projected | Median alloc, bytes |
|---|---:|---:|
| 1,024 keys, narrow history | 2.63 → 1.95 ms | 2,024,168 → 1,049,320 |
| Deep, retain one | 2.07 → 1.03 ms | 2,142,904 → 795,832 |
| Deep, retain majority | 1.95 → 1.76 ms | 2,067,640 → 1,762,488 |
| Repeated ordinary entries | 136 → 90 µs | 171,832 → 67,960 |

This measures prepare-only on a checkpoint, not end-to-end apply.
It passed the 8% allocation selection gate in all three main lanes;
the independent durable test compares journals and reopened objects.
