# LR224: retained source bytes can reverse the release-pair win

[Cross-Backup First, October 2026](https://www.mdpi.com/2079-9292/15/20/4712) studies historical-base selection; [MedFS, FAST 2025](https://www.usenix.org/system/files/fast25-wu.pdf) shows why delta savings alone do not price the cost of keeping or relocating their bases. These are different systems. Here the native authority planner is exercised on the authenticated Lua and nginx release pairs through actual prune and rewrite.

Run archive optimization in independent stores with compiled transforms off or on. Delete the older key, prune history, finalize packs, reopen and verify the survivor, then run the native optimizer again with survivor weight one. Count actual allocated bytes and how many original source chunks are still present. Removing the visible basis did not release physical allocation in either family before a new selection.

| Family | Compiled option | Raw chunks of removed basis retained | Total allocation after reoptimization |
|---|---|---:|---:|
| Lua | off | 0/5 | 462,848 B (CDC) |
| Lua | on | 5/5 until reoptimization, then 0/5 | 458,752 B (CDC) |
| nginx | off | 0/21 | 1,490,944 B (CDC) |
| nginx | on | 21/21 even after reoptimization | 1,708,032 B (relative) |

The forward nginx delta stayed chosen with the tested lifecycle policy. It retains the original basis chunks even though the public older object is gone; the final store is 217,088 B larger than the stock survivor. That is a policy tradeoff, not a consistency failure: exact read and deep verification passed. Next isolate migration-weight effects and test ingest direction before proposing a default. Use the LR222 archives and helpers, plus this test, with selected MA443.
