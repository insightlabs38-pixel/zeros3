# MA3108 · Checked selection of one persisted archived version

The candidate checked the complete persisted history row and
materialized only the match. Both normal and race runs matched 5,400
point results and restored three exact bodies after reopen, plus seven
encoding and validation controls including a bad trailing row and
first-match precedence for duplicate IDs.

| Retained versions | Stock median time | Projection median | Allocated bytes, stock → projection |
|---|---:|---:|---:|
| 8 | 2.9 µs | 1.4 µs | 2,768 → 358 |
| 64 | 18.0 µs | 3.1 µs | 22,032 → 358 |
| 512 | 180.1 µs | 17.9 µs | 176,912 → 358 |

The 512-row paired median was 0.10× stock, with 0.99× unchanged
control. These are warm local lookup measurements, not replication
or restore throughput. MA3116 qualifies a standalone patch with
the existing lock; MA3110 tests generation pinning separately.
