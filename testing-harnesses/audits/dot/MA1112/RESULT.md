# MA1112: independently applicable SST serving memo

**Retain the patch for integration review.** Applies to the pristine integrated DF65/66 source engine blob `ad201b7b62de76304dc5e85d80a3d9c9cb400a08` with patch fuzz zero; reconstructed source is byte-identical to the tested tree. Includes the earlier parse-once change and typed-only memo. No dense or sparse prefix index, cache limit increase, or wire-format change. Only the verified serving path receives the memo; Verify bypasses it.

Cold local boundary and empty-range reads matched bytes and physical fetch counts. 54 signed 4 KiB-style reads across three real table roots (wide plain, wide Snappy, narrow RocksDB LZ4HC) were exact, including a fresh cache and Verify bypass. With the existing 8 MiB shared cache and conservative typed accounting, the 3 typed entries charged 3,668,168 bytes and total residency charged 5,355,036 bytes. That estimate intentionally charges the raw command backing even when no command view retains it. Focused and race qualification also passed strict producer identity.

For timing, see MA1108's separately instrumented paired signed runs, not this correctness run. Rebuild from the frozen upstream blob, use fixture pins and the MA866 fixture recipe, then apply this patch rather than applying MA866 twice. This patch remains distinct from the Parquet cumulative patch MA1106.
