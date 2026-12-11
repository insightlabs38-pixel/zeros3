# MA1318: disjoint memo clone guard trades off late overlaps

Modes compare the original digest copy, the qualified no-copy
cleanup (MA1315), and an additional pre-scan that avoids touching the
immutable map when no selected digest is present. The last uses a
same-pointer CAS so a concurrent replacement is still rechecked.
The deterministic replacement test passed, as did all 105 paired
state/accounting observations.

Per-call medians, computed from seven alternating runs averaging
eight calls each, against the qualified no-copy cleanup:

| Warm 8,192-entry memo, 16,384 IDs | No-copy time | Pre-scan time | No-copy → pre-scan alloc |
|---|---:|---:|---:|
| Disjoint | 1.113 ms | 0.500 ms | 787,136 → 0 B |
| Early overlap | 1.467 ms | 1.334 ms | 787,136 → 787,136 B |
| Late overlap | 1.059 ms | 1.597 ms | 787,136 → 787,136 B |

The late match costs about 51% more without lowering allocation.
Absent memo was already allocation-free with MA1315. These are
controlled cleanup costs, not mixed-store end-to-end gains.
Reject the extra scan as a default; preserve the experiment for any
future workload with demonstrated, predictable disjointness.
