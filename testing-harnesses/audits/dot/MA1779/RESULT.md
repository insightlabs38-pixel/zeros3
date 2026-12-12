# MA1779: skip rebuilding shard keys when every requested shard is ready

Pinned DF79 engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Direct A/B test of a combined prototype (ready-bit fast return plus typed keys and cheaper canonical path construction). With cached directory readiness enabled, checks both levels before constructing maps, slices, and claims. Any miss and the explicit no-cache ablation use the old algorithmic structure. Twelve matching shapes check exact directories created and mkdir/fsync events, then check readiness and no unexpected warm work.

| Warm distinct-like shapes | Incumbent ns/op | Prototype ns/op | Incumbent allocs/op | Prototype |
|---|---:|---:|---:|---:|
| 1 item | 542 | 6 | 8 | 0 |
| 32 items | 7,163 | 45 | 85 | 0 |
| 256 items | 46,553 | 344 | 459 | 0 |

Five alternating independent paired repetitions. These are helper-only numbers, not a throughput claim. MA1780 separates the warm guard from cold changes and tests complete native publication.

Reproduce on disposable pinned source: `python3 generate.py zeros3.go`, gofmt, and copy `ma1779_test.go` to the root. Run `go test -short -v -count=1 -run '^TestMA1779'`.
