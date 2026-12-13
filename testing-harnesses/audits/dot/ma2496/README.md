# MA2496: compose the tested replication metadata and exact wire paths

Combine MA2473 descriptor reuse, MA2474 equivalent-replica skip roster and MA2491 large commit byte formatter on the original integrated DF84/85 engine. Require independent passing receipts for all, zero-fuzz exact reapplication of the combined patch, actual signed writes and no-op checks with ordinary/bulk/restore/dry-run controls, and focused races. No protocol change, transfer latency claim or new branch integration. Apply this bundle alone, not over its component patches.
