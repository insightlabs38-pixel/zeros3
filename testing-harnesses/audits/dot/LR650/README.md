# LR650: isolate DF80 read-ahead during historical promotion
Pinned `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Eight actual
three-promotion histories; bounded hot copy and unchanged normal tier
placement. Copy-phase bytes measured after pending reads settled.
Each promoted range served locally and final protected backup restored
byte-exactly. Final +24,576 ext4 bytes across all arms.

| Family | Standard rewrite | Hot copy / read-ahead on | No ahead for copy | No ahead through maintenance |
| --- | ---: | ---: | ---: | ---: |
| curl | 113.641 MB | 8.966 MB | 6.574 MB | 4.887 MB |
| zstd | 63.146 MB | 7.650 MB | 6.290 MB | 4.930 MB |

GET+PUT totals. Stock-shadow zstd differed from LR647 (8.027 MB);
a timing-sensitive speculative path can quiesce at different
points. Direct copy-only GET bytes with ahead on were 1.41–1.54 MB
(curl) or 1.08–1.46 MB (zstd), versus 0.688–0.705 MB disabled.
Copying wrote the same verified hot payload, not a smaller one.

The test toggles a process-wide control in an isolated, sequential
run only. Do not disable serving read-ahead or claim a deployment
policy from these two histories. LR654 tests a scoped maintenance
handle that still allows ordinary serving speculation.
Replay the test with LR642 helper, LR631 archives, ext4 scratch,
and `go test -short -v -run '^TestLR650CurrentRepeatHistoricalPromotionLifecycle$' -count=1`.
