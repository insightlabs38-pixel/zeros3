# LR274: repeated proof reads hit an already resident pack

**Complete. No maintenance change selected.** This is a native Linux filesystem accounting result, not a wall-time benchmark.

| Owned ext4 trial | Audited pack pages before / after eviction | Reachability read_bytes | Later phases read_bytes | Whole Verify read_bytes |
|---|---:|---:|---:|---:|
| Scoped cold, three alternating repeats | 3180 / 0 each, no eviction errors | 13,025,280 each | 0 each | 13,025,280 each |
| Explicitly primed, three repeats | no eviction | 0 | 0 | 0 |

Each run used a fresh allowed test store from the same three genuine curl releases and completed native deep Verify with the same three manifests and 189 chunk references. Fixture creation and optional priming/eviction are outside the counters. The cold path recorded the exact same process read_bytes at every subsequent stage, including pack validation, journal and whole object proof, with no mid-operation cache intervention.

[LR273](../LR273/RESULT.md) counted 36,357,592 B of software demand for the natural history, against 13,003,321 B of unique localized extents. This separate experiment finds no corresponding repeated read_bytes after the first phase on this fixture. It does not attribute device traffic to individual files, prove physical-media traffic below the filesystem, rule out CPU/decompression cost, or establish behavior above the available cache. No proof or intentional fresh check is removed. Candidate priority moves from a shared I/O scheduler to profiling repeated **CPU** work while retaining independent validation.

See [plan](PLAN.md), [actual phase log](phase.log), and [instrumented source identity](source.sha256). The kernel representation of this mount reported ext2/ext3; its owned block filesystem is ext4. No global cache dropping.
