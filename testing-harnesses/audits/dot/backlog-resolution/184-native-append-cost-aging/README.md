# 184: Native GreedyDual logical reread cost trial

Independent exact DF143 source. Unit183 reference showed potentially large logical reread reductions from weighting same-size state entries by base reconstruction cost. Prototype a bounded native min-heap of 4096 append digest states, with GreedyDual priority equal to eviction aging floor plus exact root size. No change to any digest, verified reconstruction, metadata or durable append contract. Cache state contains root size from the committed entry; heap ties use recency. Normalize ranks on uint64 addition overflow without changing ordering. This is an experimental native patch, not accepted.

Actual native mixed-size stream workloads: 7200 possible keys, four shifting phases, 32,000 appends per run, 68% skewed to a moving set; real CLDR/CRD ranges, common small records, occasional 256KiB initial root; two frozen RNG seeds, two interleaved rotations per arm plus initial stock run. Count actual native full append reread increments, weighted by the corresponding exact base object length (logical reread bytes, not physical I/O; underlying encoding and cache affect real cost). All final native roots compared against exact bytes after reopen and native deep verify.

| Seed | Stock / trial misses | Stock / trial logical reread | Stock / trial median wall |
|---|---:|---:|---:|
|17|1599/1759|27.775MB/2.668MB|2615/2665ms|
|47|1590/1775|33.238MB/2.681MB|2364/1955ms|

Logical reread bytes -90.4/-91.9%, with more cheap misses and mixed total wall. Native actual 4096 state bound preserved. Original scan and uniform/warm controls pass exact; scan64→0 rereads. Small working-set shift stock0/0 rereads, raw-cost candidate1025/0. That matches reference and reveals a remaining avoidable recency distortion: equal or near-equal root sizes get artificially separated after a tiny append. Held raw-priority variant. A separate candidate uses geometric cost bands and a retained growth anchor to avoid threshold cliffs; compare same real workloads and boundary shift before default. Producer identity and independent experimental replay pass; no G1 or cumulative qualification claim.
