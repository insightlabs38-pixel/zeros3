# MA1331: projecting current roots is a small whole-apply change

MA1328's projector matched the qualified MA1327 path in all 24
durable store copies. The independent 1,024-key holdout uses real
curl release path names and synthetic controlled version histories;
the other lane touches 24 keys. Both wrote byte-identical journals
and reopened with identical versions and current values.

| Case | Median allocated bytes | Median wall |
|---|---:|---:|
| Curl-name holdout | 7,309,280 → 7,123,208 | 12.35 → 11.77 ms |
| Short control | 164,680 → 158,696 | 0.81 → 0.87 ms |

The holdout lowered allocations in four of four pairs, but only
by 2.5% for the whole apply, despite a 17% preparation win in
MA1328. Wall favored it in two of four pairs in each lane.
Retain the exact experiment; do not add another product variant
or attach it to the qualified combined prune patch.
