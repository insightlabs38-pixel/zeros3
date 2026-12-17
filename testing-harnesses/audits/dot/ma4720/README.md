# MA4720 complete: persisted metadata-locator scan versus lookup

All variants returned the same kept metadata pack IDs with two real
persisted locator levels on DF121/122. The test used more than
65,000 real packed rows and both sparse and denser live manifests,
not a synthetic locator map. Both normal and race passed.

Median ordinary wall for 16 classifications:
| Live manifests / packed digests | Sweep A | Direct | Batched | Sweep A2 |
| --- | ---: | ---: | ---: | ---: |
| 1 / 65,538 | 133.72 ms | 0.0105 ms | 0.0109 ms | 123.76 ms |
| 1,025 / 68,610 | 140.58 ms | 4.22 ms | 3.14 ms | 134.70 ms |

For the denser fixture, allocation fell 8.42→2.10 MB direct or
2.25 MB batched. Race showed the same exact set and direction.
These are steady-process metadata lookups allowed to use the page
cache, not a whole-offload acceleration or a cold-device claim.
[MA4732](../ma4732/PLAN.md) qualifies a conservative alternative only
in the sparse regime and keeps the binary sweep elsewhere.
