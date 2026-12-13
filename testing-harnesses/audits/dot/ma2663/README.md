# MA2663: one local sync-plan digest table on DF88

Retest the first-offset idea from LR739 on the sealed DF88 input.
The offset map already knows whether a digest was encountered, so the
separate seen map is redundant. A comma-ok lookup preserves the first
occurrence even at offset zero. No digest, order, payload, or wire change.

Five paired runs of plan preparation used actual CDC descriptors from
pinned curl, CMake and nginx archives. The one-map variant used respectively
14,568 → 11,072, 28,904 → 22,336, and 3,560 → 2,624 B/op.
Median time fell 31%, 28%, and 38% in those isolated lanes. The wide
all-unique case used 9.81 → 8.07 MB/op; the 48,000-entry repeated cases
allocated 3.49 → 1.75 MB/op. These are planner metrics, not S3 wall time.

A first-16 fingerprint sample plus small capacity cut the fully repeated
cases to under 4 KB/op, but missed late repeats and used 9.81 MB/op and
8.46 ms for first-duplicate-then-unique, versus 8.07 MB and 4.34 ms for
one map. Keep the one-map patch and do not enable that heuristic.

The benchmark checks exact stock plans, first offsets, logical totals and
unique order. Five focused and five race groups passed, covering signed
native/ordinary directory parity, overlapped replication and mutation.
Base MA2658 `344741835c6bc6940fc14c92275758a88a195155`; candidate
`fe16d20229b50492be27e3f5695b1b54a19f5ab6`. The candidate stamp is
regenerated when assembling a sealed bundle. No whole-suite claim.
