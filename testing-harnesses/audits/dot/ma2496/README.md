# MA2496: compose the tested replication metadata and exact wire paths

Combine MA2473 descriptor reuse, MA2474 equivalent-replica skip roster and MA2491 large commit byte formatter on the original integrated DF84/85 engine. Require independent passing receipts for all, zero-fuzz exact reapplication of the combined patch, actual signed writes and no-op checks with ordinary/bulk/restore/dry-run controls, and focused races. No protocol change, transfer latency claim or new branch integration. Apply this bundle alone, not over its component patches.

## Result
All three input patches and the combined diff reapplied with zero fuzz, yielding exact engine 1f90e8455885e0f8d662e19f673252c80735a915. Eight focused native checks and three targeted races passed. The large signed exact JSON path, real no-op behavior, local mutation detection and ordinary/legacy/bulk restore and replication controls stayed intact. Do not infer additive or overall transfer speedup.
