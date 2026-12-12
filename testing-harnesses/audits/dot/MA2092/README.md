# MA2092: actual signed reads at authority piece fanout

Use one proven native XD body over public curl source text, publish it
through the normal CAS/authority path with 16, 256 or 1,024 genuine
verified pieces, and read warm compiled programs over signed 4 KiB
requests. The fanout control is constructed; it does not claim that a
default optimizer chooses these geometries. Same binary, five alternating
pairs per shape, same 18 warm cache hits in every arm. All 540 timed
responses restored exact bytes (+270 warm-up).

| Pieces | Median allocation | Median CPU | Median wall |
|---|---:|---:|---:|
| 16 | 0.987 | 1.072 | 1.053 |
| 256 | 0.859 | 0.956 | 0.927 |
| 1,024 | 0.764 | 0.820 | 0.848 |

Allocation fell in every pair. The 1,024-piece gauge includes both
slice sizing and batched hashing and also won all five CPU/wall pairs.
Sixteen-piece requests saved little, with mixed timing, so follow up
with a higher lower bound for exact reservation rather than claiming a
blanket small-record benefit. These are actual loopback S3 request
allocations and CPU for this high-fanout fixture, not a general workload
speedup or external network benchmark.
