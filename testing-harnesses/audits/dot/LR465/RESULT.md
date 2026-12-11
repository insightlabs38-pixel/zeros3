# LR465: sealed publication copies cost most on tiny objects

[XLL (NSDI 2026)](https://www.usenix.org/system/files/nsdi26-shawger.pdf)
removes duplicated *values* between consensus and a database.
ZeroS3 already separates body chunks. Its opt-in unified mode
duplicates visibility frames for recovery, not object bodies.
On each of three local fixtures with 36 puts, every authenticated
publication-unit frame matched the bytes in the sealed visibility
journal at the unit's offset.

| PUT body | Duplicate frame bytes | Sealed unit records, charged bytes | Rewrite bytes at explicit 100% ceiling |
|---|---:|---:|---:|
| 1 KiB | 7,620 | 14,136 | 52,230 |
| 64 KiB | 7,680 | 14,196 | 2,377,365 |
| 1 MiB | 7,656 | 14,172 | 32,786 |

No pack was selected at the 50% live ceiling in any lane.
An explicit 100% ceiling removed the unit records. All current
bodies and all archived version listings stayed exact after reopen.
On the 1 KiB fixture the unified branch had about 27% more sealed
pack-file bytes before repack; about 1 extra allocated 4 KiB block
across the store remained afterward. At 64 KiB the rewrite copied
about 167 bytes per byte reclaimed. At 1 MiB most data was already
in other packs, so the affected pack had a much smaller carry cost.
No background compaction or durability change is recommended from
this count. If units matter on a real small-object workload, first
measure when existing natural rewrites remove them.
