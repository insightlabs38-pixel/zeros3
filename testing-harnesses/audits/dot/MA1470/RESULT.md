# MA1470: reuse cold preset index scratch without changing a read or proof

A two-slot scratch reservoir reuses the decoded row table, exact digest-check workspace and buffered scanner for healthy local preset load paths. Every call still validates the same complete layout and dictionary; temp file references are released at return. Retention is bounded by two workspaces and 4,096 rows per workspace, with original temporary fallback past that size.

| Cold signed GET cohort | Stock → scratch malloc bytes/request | Stock → scratch wall per 64 requests |
|---|---:|---:|
| 400 objects | 148,474→43,560 | 7.19→4.79 ms |
| 1,536 objects | 428,449→34,086 | 14.04→9.26 ms |

Both fixture arms made exactly the same layout/primary-dictionary reads, read the same bytes, and returned exact bodies. Scratch was faster in all ten bracket pairs. This deliberately forces one cold dictionary and manifest per request; warm-cache reads need none of this work, and these are local file/API/allocation results, not SSD latency claims. A clean preset-only integration should be qualified separately.
