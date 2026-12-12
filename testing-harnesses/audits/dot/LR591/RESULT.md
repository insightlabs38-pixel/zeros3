# LR591: directory-block savings after fresh and returning writes

Pinned native DF79 engine blob: `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. On ext4, create 1,536 regular objects, expire 1,152 using the native history pruner and offline GC, then add 768. Each workload is paired with and without an exclusively owned empty-directory cleanup. Two pairs reverse arm order. Post-write reachability confirms 1,152 current roots in every arm; eight ordinary signed 4 KiB reads per arm verify new payload bytes.

| Follow-up writes | No cleanup: final directory bytes | Cleanup: final directory bytes | Ingest time, cleanup versus original (paired) |
|---|---:|---:|---:|
| Fresh payloads | 10,387,456 | 5,738,496 | +9%, +7% |
| Return of expired payloads | 7,290,880 | 5,726,208 | +26%, +20% |

Cleanup initially removed 1,195 directories and cut directory allocation from 7,290,880 to 2,396,160 B. After writes, the saving persisted at 4,648,960 B with fresh data but only 1,564,672 B when old shard paths were reused. Timings are exploratory two-pair wall time, not a sustained-throughput or tail claim. They exclude the cleanup itself. Do not change the default based on these results.

No engine patch. Run `lr591_test.go` against pinned DF79 as a root test; set **GOTMPDIR** to the ext4 test volume under Go 1.27. Scratch stores only.
