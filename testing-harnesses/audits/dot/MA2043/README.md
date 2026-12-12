# MA2043: coalesce the first disk-cache directory scan
DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Normal
signed first reads after fresh reopen with 1,024 resident disk-cache
files, three rotated pairs per reader count. A striped cold-start
guard excludes duplicate creation for one store; normal cached
client lookup still avoids the guard. Closes share the initialization
stripe. All 150 signed responses exact; identical bytes per arm.

| Simultaneous reads | Stock cache opens per wave | Guarded |
| --- | --- | --- |
| 1 | 1, 1, 1 | 1, 1, 1 |
| 8 | 2, 2, 3 | 1, 1, 1 |
| 16 | 2, 2, 2 | 1, 1, 1 |

Wave timing mixed. This verifies redundant local scans eliminated,
not a user latency claim. No remote backend payload change.
MA2046 tests a clean candidate with separate roots and reopen races.

Replay in pinned temporary Go package with explicit ext4 fixture
from MA2018 and MA2042 source for the generator.
Run TestMA2043CoalesceConcurrentFirstSignedCacheOpen.
