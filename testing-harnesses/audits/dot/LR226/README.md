# LR226: using the newest release as basis prevents stale source pins

[Cross-Backup First, October 2026](https://www.mdpi.com/2079-9292/15/20/4712) motivates measuring the cost of a base choice beyond its delta length. Test a native orientation control using the same signed/distributed release pairs as LR224. Import the newer release first and the older second into a disposable store, so the existing chronological planner can select the newest bytes as basis. No planner changes, no new wire format, and no changes to the original release bytes. Then prune the logically older release and verify the whole surviving target and ranges after reopening.

| Family | Forward / newest-first pair | Forward / newest-first survivor after ordinary reoptimization |
|---|---:|---:|
| Lua | 606,208 / 614,400 B | 458,752 / 454,656 B |
| nginx | 1,859,584 / 1,839,104 B | 1,708,032 / 1,478,656 B |

Both reverse selections actually encoded the older release against the newer. After pruning with the same tested policy, the newer nginx release remained normal CDC and no original old basis chunks were pinned. The forward alternative kept all old basis chunks. This is encouraging for planned history imports, not a recommendation to falsify creation dates or to add unconstrained reverse bases to the live optimizer. A general candidate needs scope, snapshot, recovery, and cost guardrails. Reproduce with selected MA443 and LR222 archives; compare directly to LR224.
