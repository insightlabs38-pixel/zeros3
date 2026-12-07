# MA503 selected: scale only the in-memory Zstd producer's buffer
**EFFECTIVE, producer allocation and scoped CPU.** Select the small capacity-only diff on MA493. A concrete already-in-memory unit source uses no more than its own remaining encoded input in the buffer request; generic and larger streams keep the old behavior. The library minimum buffer stays intact. No altered header reading, FCS interpretation, planner budget, persisted format or exact output.

* Across original producer tests, scaled allocation fell 26–33% across Zstd widths 16/128/561; the 561 direct-codec case remains outside ordinary synchronous admission. [Measured table](MEASURED.md).
* The four one-CPU placebo-controlled 128 Zstd pairs improve CPU 11.9–34.7%, while alias drift stays within about 9% in that codec. Plain allocation unchanged, no repeated plain-control loss. [Matched evidence](../MA508/MATCHED.md).
* Equal 18 producer mode/stat/checkpoint/replay witnesses, 17 exact Parquet recipes, native LZ4/Zstd RocksDB range controls, affected parallel/race, vet and one-file build. No direct-input-parser patch selected. [Final evidence](../MA508/raw).
* Cumulative allocation saved is not peak memory or stored bytes. No unchanged-read CPU claim. [Rebuild exact overlay](../RECENT_DF50.md).
