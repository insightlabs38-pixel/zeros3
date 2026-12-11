# MA1414: observe actual offline and online staging handle scope

Test-only instrumentation of the qualified [MA1411](../MA1411/RESULT.md) engine (SHA-256 `cfa41ea6277f3f22ebf0b451c0e60d77a8f00e591cc9782a6d2f77043589be4e`). Counters at parallel worker-state initialization distinguish a worker-local handle set from the stock shared path. They do not count individual descriptors or simultaneous workers.

Identical seeded 40-pack clones performed real staging. Exclusive offline repack wrote five replacement packs and all 156 worker states received a local handle set. Live maintenance wrote two replacement packs and none of its 62 worker states received a local set. Both were deeply verified on reopen and every seventeenth acknowledged object matched byte-for-byte. No performance comparison between these different work amounts, and no new engine patch.
