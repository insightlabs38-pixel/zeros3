# MA322: Share sync plan membership and first disk offsets

**Selected.** Use the first-offset map for dedup membership as well as
local upload rereads. Keep the existing local planner contract, including
a real first offset of zero. Only the explicitly named relay/remote-restore
builder drops the construction map when it returns, as those paths don't
read the local file. Ordering, first-occurrence length and published bytes
are unchanged.

| Chunk rows / distinct digests | Allocated bytes stock → candidate | Local CPU / stock | A/A | Relay CPU / stock |
|---|---:|---:|---:|---:|
| 128 / 5 | 13,544 → 6,976 | .687 | 1.066 | .710 |
| 4,096 / 4,096 | 791,192 → 572,760 | .735 | 1.049 | .771 |
| 32,768 / 31 | 3,496,600 → 1,749,144 | .641 | 1.061 | .673 |
| 131,072 / 8,192 | 14,694,936 → 7,704,856 | .389 | .968 | .523 |
| 131,072 / 131,072 | 30,382,616 → 23,392,536 | .633 | 1.110 | .648 |

Seven paired rotations. This is the planning cost, not network transfer
or process RSS. Native sync (bulk and per-chunk), replication, snapshot
restore, mutation refusal and separate nonzero-offset signed transfer
checks preserve all results. Initial comparator mapping explicitly
passed the local-offset flag; review found existing direct helper users,
so the final production wrapper keeps local offsets by default.
