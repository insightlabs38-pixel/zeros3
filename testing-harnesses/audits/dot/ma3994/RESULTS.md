# MA3994 outcome: typed binary journal consumption

The 3,200-operation fixture exercised actual history during
overwrites and deletes. Six exact scope+format cases passed
normal and race, plus existing signed projection replication.
No payload fields skip validation, no projection wire change.
Seven rotated rounds, normal fixture medians:

| J2 scope | Stock → typed allocated bytes | Stock → typed elapsed |
|---|---:|---:|
| All | 2,609,976 → 1,916,616 | 4.06 → 3.53 ms |
| Prefix | 2,588,368 → 1,900,240 | 4.02 → 3.25 ms |
| Absent | 2,515,408 → 1,827,000 | 3.37 → 3.14 ms |

Legacy allocations were unchanged to within 16 bytes and timing
mixed. This is journal suffix discovery, not full signed request
latency. The next qualification should test the uninstrumented
patch, ensure specific compact PUT/DELETE generations were seen,
and require both Linux builds plus exact inverse.
