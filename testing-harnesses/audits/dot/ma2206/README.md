# MA2206: Wider signed holdout for hard-bounded write scratch

Seven paired repetitions with five variants, two cache states, and four visible objects: 280 exact signed responses and identical cache-file images. Cold median 478 writes and 7,831,552 origin bytes; post-restart 0 writes and 0 origin bytes. New scratch arrays in cold fill fell from 478 to median 2 in every reuse arm. Retained arrays peaked at 2 for all bounded arms in this fixture.

| Scratch mode | Cold allocation ratio | Cold wall ratio | Allocation wins |
|---|---:|---:|---:|
| sync.Pool | 0.936 | 0.973 | 4/7 |
| max 2 idle | 0.870 | 1.114 | 5/7 |
| max 8 idle | 0.881 | 1.129 | 5/7 |
| max 4 idle | 0.877 | 0.971 | 6/7 |

Warm read timing/allocation varied with no scratch writes. A cap of four would bound idle scratch to 65,568 payload bytes (excluding header/channel overhead), while any active borrowers are governed by ongoing write work not the idle cap. This remains an allocation improvement, not a proven endpoint latency improvement.
