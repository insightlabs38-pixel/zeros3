# MA715: valid checkpoint payoff changes with history depth

Closed DF62 and actual ext4 scratch. Same exact pack inventory and namespace digest in each enabled/disabled pair, including the suffix object. 1,500 keys plus suffix; fresh keys only or three historic versions per key. Seven warm-cache alternating triples per case; ratios use the middle lane against the mean of the outside pair, expressed checkpoint/replay. CPU is process rusage. No changed engine and no cold cache or full service startup claim.

| Historical versions per key | CPU ratio | Wall ratio | Allocated bytes ratio |
|---|---:|---:|---:|
| 0 | 0.999 | 0.776 | 1.735 |
| 3 | 0.355 | 0.244 | 0.430 |

History-heavy fixture CPU won every triple, range 0.206–0.453; wall 0.142–0.325; replay allocated ~8.44 MB versus ~3.63 MB enabled. Fresh fixture CPU ranged 0.916–1.381 and checkpoint consumed ~2.92 MB versus ~1.68 MB replay; not a general CPU or memory improvement. Peak/retained/RSS not measured. Measure checkpoint/journal, segment and pack phases separately, then first application use before selecting a startup policy. No push outside audit/dot.
