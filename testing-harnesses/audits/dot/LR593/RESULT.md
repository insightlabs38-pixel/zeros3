# LR593: durability cost of a sparse directory topology

Filesystem projection on Linux ext4, not a ZeroS3 format implementation. For each arm, prepare the shard tree and fsync changed parents once. Then 1 or 8 writers publish 1,024 independent 8 KiB digest-named files, with each 32-entry batch doing write+file sync, rename, and sync of exactly its touched destination directories. Validate every byte after publication. Rotating layouts, three independent scratch stores per writer count/layout. Does not measure power-loss replay, per-writer directory creation, ZeroS3 journals, media flush counters, or container installation.

| Prefix bits | Created directories | Setup parent fsyncs | Post-rename fsync calls | 1 writer: total median | 8 writers: total median |
|---:|---:|---:|---:|---:|---:|
| 0 | 0 | 0 | 32 | 831 ms | 246 ms |
| 8 | 252 | 1 | 973 | 882 ms | 271 ms |
| 16 | 1,270 | 253 | 1,024 | 794 ms | 304 ms |

One writer: shallower paths did not beat the two-level control. Eight writers: both lower medians, but the 8-bit case was nearly tied in one matched repeat (244 vs 244 ms). Competing flush activity and host variance make throughput conclusions tentative. The clear direct differences are fewer first-use directories and fewer fsync calls, not a guaranteed latency win. Directory setup has its own column in the raw receipt; totals include it. No new layout or default.

[DeLFS (OSDI '26)](https://www.usenix.org/system/files/osdi26-ahn.pdf) distributes metadata ownership and separates lock-critical and deferrable work in a log-structured filesystem. [Oxbow (OSDI '26)](https://www.usenix.org/conference/osdi26/presentation/kim-jongyul) decouples fsync and background commits using a host/device journal and is not a portable ext4 mechanism. [WOLVES (OSDI '25)](https://www.usenix.org/conference/osdi25/presentation/pan) motivates fewer ordered metadata writes, but relies on a distinct persistent-memory file system and crash-consistency design. The [Linux locking specification](https://docs.kernel.org/filesystems/directory-locking.html) gives a separate reason to test contention rather than presume clustering makes durable creates faster.

Reproduce: `go run durable_layout.go /path/to/ext4/scratch` with Go 1.27. Only scratch fixtures are created.
