# MA1768: borrow already-validated binary manifest rows in a short stats scan

Pinned DF79 engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Test-only view of validated ZMF2/ZMF4 rows for the short full-stats pass only. The incumbent copies digest and cumulative-length arrays; the view visits the exact same digest/length pairs retained by the native decoder. Hash and structural validation remain in place. Graph, observer, maintenance memo and long-lived verdict paths are deliberately excluded.

Four genuine native layout controls: 256 objects/2,816 references each for JSON, loose binary and loose compact, and 1,024 objects/references for compact inline manifests. The sample inline case genuinely used a verified packed manifest record. Seven alternating pairs, all 56 whole reports exact and four exact signed range checks.

| Native layout | Stock → borrowed allocated bytes | Stock → borrowed elapsed ms |
|---|---:|---:|
| JSON, not eligible | 1,527,864 → 1,524,024 | 2.53 → 3.11 |
| Loose ZMF2 | 1,222,632 → 1,116,064 | 2.32 → 2.24 |
| Loose ZMF4 | 1,144,976 → 1,022,088 | 1.74 → 1.87 |
| Inline ZMF4 | 1,786,360 → 1,745,384 | 2.31 → 2.50 |

Loose binary paths allocated 9–11% less in this fixture, but wall time was not robust, and even the identical JSON layout showed timing drift. The inline view reduced allocation count rather than much total memory. Do not claim retained heap savings (the view pins its decoder buffer) or a general speedup. A wider native fixture is separate.

Apply the test-only diff at pinned DF79, copy the adjacent test to the core package, and run `go test -short -v -count=1 -run '^TestMA1768StatsBorrowedManifestRows$'` serially.
