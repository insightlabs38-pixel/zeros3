# ZeroS3 Dot research state

- MA56 closed EFFECTIVE, 2026-12-05T11:06:29Z. Verified two offline configuration defects and exact cap-aware read-cache acceleration. Final sparse 393,216-row stress: 554 to 122 ms and 76.48 to 25.46 MB allocated; zero allocations on tiny/shared keys. The native close/reopen kept five identical decisions and reused 18 read costs.
- Reviewed closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 lines 88660–89562, plus adjacent read-cost/cache callers. Latest upstream observed fa57fbe5ea07013ee4e0b216cb113196bd9cc0ed. Independent experiments and tested patch composition are only on audit/dot.
- Next LR37: exact persisted read-cost value compression with native file controls. Next implementation range begins at DF39 line 89564 or the equivalent on the newest closed pin. See MA56/NEXT.md. No lease claimed.
