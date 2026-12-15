# LR930: buffer ownership matters independently of buffer reuse
[High-performance DBMSs with io_uring (PVLDB 2026)](https://www.vldb.org/pvldb/vol19/p2317-jasny.pdf)
separates I/O ownership from buffer registration and finds
cost crossover by message size and workload. Its results
concern kernel mappings and are not evidence that ZeroS3
should use io_uring. [Compression-aware GPU buffering (2026)](https://link.springer.com/content/pdf/10.1007/s13222-026-00560-w)
separates encoded and decoded representation placement and
shows that the winning policy changes with the bottleneck.
The ZeroS3 experiment is narrower: reuse verified buffers
where an unchanged reader already supports this, without
changing native I/O or decode ordering.

Independent finite model: 9,816 states across eight records,
depth 1/2/3/4/8 and one/two workers. Slot-owned scratch had
no overwritten ready records in ten configurations. Worker
ownership had a counterexample in eight (all depth >1).
A published completion can still be awaiting consumption
when the same worker reads another record. The negative
control is a simulation, not an existing ZeroS3 flaw.

Nominal-byte model compares no scratch with per-slot
power-of-two growth; it is not Go allocation or peak RSS.
All four 4-record shapes allocate more in the reuse model.
At 64 records, nominal savings vary with sizing (40–84%).
Native measurements and small/loose guards are essential.
