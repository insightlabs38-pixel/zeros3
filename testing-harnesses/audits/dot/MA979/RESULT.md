# MA979: concurrent signed requests favor the simpler bounded async default

Exact signed native 4 KiB and 64 KiB requests ran concurrently on a real SQLite fixture, with pre-signed independent requests, start barriers, and 2 or 8 simultaneous clients. Five counterbalanced rounds per arm, 3,000 exact signed responses, and an exact whole native control. Both candidate streaming behaviors are gated at 16 KiB, so wider requests themselves retain the incumbent reader.

| Clients | Comparison | Short p95 | Wide peer p95 | Wall | CPU | Allocated bytes |
|---|---|---:|---:|---:|---:|---:|
| 2 | async / fixed | 0.968 | 0.761 | 0.661 | 0.694 | 0.459 |
| 2 | sync / fixed | 0.727 | 0.599 | 0.747 | 0.759 | 0.455 |
| 2 | sync / async | 0.873 | 0.873 | 0.889 | 0.891 | 0.995 |
| 8 | async / fixed | 0.691 | 0.768 | 0.712 | 0.710 | 0.458 |
| 8 | sync / fixed | 0.508 | 0.606 | 0.686 | 0.703 | 0.455 |
| 8 | sync / async | 0.949 | 1.054 | 1.028 | 0.993 | 0.993 |

Right-sized async consistently saves about 54% of mixed-workload allocation versus fixed staging and improves measured wall/CPU. Synchronous can help at two clients, but eight-client wall and the wide peer p95 are slightly worse than async, while CPU and allocation are effectively tied. Keep MA974 bounded async as the default candidate; do not promote the synchronous alternative. These are local signed loopback measurements with 2 Go execution threads, not production network promises.
