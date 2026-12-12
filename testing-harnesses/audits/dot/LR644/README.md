# LR644: repeat the bounded hot-copy test through three promotions

Pinned DF79. Per source, promote three distinct genuine historical
bodies under the same key, then run normal tier placement after
each transition. Compare ordinary placement with an initial
verified bounded hot copy. The copy is a test prototype, not a
new production command. Repeating it on an already-hot body did
nothing. Each phase preserved exact local signed current reads
after reopen; the final protected backup and independent local
restore preserved all acknowledged bodies.

| Family | Three-stage maintenance transfer, ordinary → hot copy | Listed payload objects, ordinary / hot copy |
| --- | ---: | ---: |
| curl | 113.63 → 4.89 MB | 4 / 2 |
| zstd | 63.14 → 4.93 MB | 4 / 2 |

Maintenance transfer includes actual bytes of remote pack/bundle
GET and PUT data during the three promotions and rebalances.
It excludes the later backup/restore. Final local allocated
bytes increased by the same 24,576 bytes per arm. The listed
object count includes old uncollected packs, not just live
references. The retained cold copy and later collection policy
still matter; do not infer a fleet storage or latency benefit.

Reproduce with the pinned DF79 package, LR642/lr642_test.go and
this test, using the same source digests and ext4 workspace.
Run go test -short -v -run '^TestLR644RepeatHistoricalPromotionLifecycle$' -count=1 .
