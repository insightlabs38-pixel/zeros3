# MA1995: exact remote index LRU movement replay

Isolated cache data-structure trial, not a signed throughput
benchmark. Mirrors the existing slice-based recency tracking
under a mutex and compares an intrusive list. Varies cache
residency and access shape under a 4 KiB-class byte charge.
Every access matched hit behavior and eviction identity; final
LRU order and charged bytes also matched.

| Warm resident entries | Uniform lookup CPU, stock → list |
| --- | ---: |
| 16 | 2.37 → 1.03 ms |
| 256 | 21.24 → 2.28 ms |
| 2,048 | 140.49 → 2.06 ms |
| 8,192 | 274.70 → 1.79 ms |

Last row is 16,384 touches; smaller rows are 32,768. Hot lookup
and churn controls are in the receipt. This synthetic benchmark
does not charge actual parsed index contents or body reads.
Native follow-up first replays legitimate parsed read-index
blobs before considering a production patch.

Standalone reproduction:
go test -v -run '^TestMA1995RemoteIndexLRUReplay$' -count=1 ma1995_test.go
