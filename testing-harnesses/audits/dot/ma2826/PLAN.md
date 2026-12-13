# MA2826: compare direct and indexed physical retirement planning

[LR805](../lr805/README.md) motivates scanning the pack descriptor table
once rather than once per still-active candidate under the same locks.
The typed lookup uses the same physical tier and ID. Keep the existing
retirement marking, immutable snapshot bitmap, lock boundaries, publish
order and old-reader state. Test candidate membership and retired-set
state with revived targets, repeated source candidates, alternate tiers,
duplicate descriptors and existing retired bits.

Native paired kernel: tiny and singleton controls through 65,536
descriptors and 128 targets. Measure Go CPU and allocations before
choosing any threshold. Existing B4 native old-reader, retirement and
concurrent workload tests are correctness controls, not lock hold time
or end-to-end benchmarks. No selected default.

Use SHA-256-shaped IDs rather than zero-padded integers; long shared
prefixes would bias the stock string-comparison path. The separate
mostly-hot lane uses unique IDs (except the intentional duplicate
descriptor) so the short-circuiting tier check does not hide byte
comparison work.
