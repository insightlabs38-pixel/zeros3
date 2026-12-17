# MA5020: fixed signed work avoids staging, CPU finding held

Exact archived stock and qualified locality candidate, no recompilation.
Two precompressed holdout geometries, alternating stock/candidate/stock
controls on clone-per-arm ext4 seeds. 18 paired rounds independently
match persisted hashes; 648 exact signed bodies and deep verification.
Cap-eight and explicit-stage controls had identical write counters.

| Default locality, cap one, 18 forced passes per arm | Text mix | Repeated-block tail |
|---|---:|---:|
| Reported writer bytes stock → candidate | 125,607 → 0 | 44,756 → 0 |
| Linux process write_bytes median stock → candidate | 159,744 → 12,288 | 86,016 → 12,288 |
| Candidate CPU faster than both stock flanks | 2/5 | 2/5 |

No stable CPU improvement. Stock controls ranged from 95 to over 1,000 ms
in the cap-one tests, and isolated high samples affected both code paths.
The numeric medians are preserved, not used to declare a speedup.
Linux process write_bytes includes other work and deferred writeback can
fall outside the window. Not device bytes or throughput. Pack IDs,
ext4 allocation and signed readbacks were exact.

The independently scheduled-path [MA5022](../ma5022/README.md) measures
real redundant passes and file creation; do not confuse that advantage
with forced-pass CPU.
