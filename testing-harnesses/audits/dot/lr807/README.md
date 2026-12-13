# LR807 — Static prefix routing for the pack inventory

The [literature notes](PLAN.md) distinguish immutable-image construction
from temporary bind tables. On already-sorted, release-data-derived
digests, a short prefix fence can route lookup into existing key storage,
provided it verifies the entire ID and physical tier. The experiment
charged construction for every query batch.

| Inventory | Queries per build | Selected alternative | Median CPU vs typed map |
|---:|---:|---|---:|
| 256 | 8 | Ordered binary | 0.028× |
| 256 | 512 | 8-bit fence | 0.233× |
| 4,096 | 128 | Ordered binary | 0.038× |
| 4,096 | 8,192 | 12-bit fence | 0.255× |
| 65,536 | 2,048 | Ordered binary | 0.054× |
| 65,536 | 131,072 | 12-bit fence | 0.408× |

Every candidate returned the exact same physical ordinal or miss for each
key, including identical prefix with a different full ID, cross-tier keys,
and a duplicate (last wins). Large dense fence won six of seven pairs;
binary search lost seven of seven at 4,096/8,192 queries. At that dense
4,096 lane, the fence allocated 57 KB/build vs 328 KB for the map. Sparse
zero-build search stayed small. These are lookup-plus-build costs, not
file validation or restart gains. Next: isolate them in native binding
and price the sorted-input guard before recommending any implementation.
