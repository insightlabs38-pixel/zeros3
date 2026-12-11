# LR532: inline manifest limits, file count and real allocation

- [MedFS, FAST 2025](https://www.usenix.org/system/files/fast25-wu.pdf), §4: use limited inline capacity where it avoids an independent write; place spills separately.
- [WOFS, OSDI 2025](https://www.usenix.org/system/files/osdi25-pan.pdf), §3: separate metadata I/O and ordering cost from raw bytes, especially in synchronous workloads.
- [ACOS, FAST 2026](https://www.usenix.org/system/files/fast26-baron-updated.pdf), §3: a production counterpoint: packing eliminates per-object files but requires copying live records to reclaim mixed containers.
- [Cheetah, EuroSys 2025](https://www.cse.ust.hk/~kaichen/papers/cheetah-eurosys25.pdf), §3: aggregate related metadata; its distributed immutable-data assumptions do not justify relaxing ZeroS3 barriers.

Test the layout inference, not the papers' durability changes.
Five valid CDC source shapes, 60 copies, three rotated runs per
cell. DF73/74 with MA1625 and a test-only limit; transaction mode.
File counts exclude directories. Allocated bytes are filesystem
`st_blocks * 512` summed over regular files after close (not total
filesystem metadata or device bytes written). 90 signed reopen
ranges matched. Logical file bytes barely changed within a format.

| Format | Inline limit | Separate manifests | Allocated bytes | Median COPY CPU, 60 ops |
|---|---:|---:|---:|---:|
| JSON | 16 KiB | 52 | 5,545,984 | 56.83 ms |
| JSON | 64 KiB | 39 | 5,509,120 | 48.94 ms |
| JSON | 128 KiB | 13 | 5,414,912 | 41.59 ms |
| Compact | 16 KiB | 39 | 2,207,744 | 19.70 ms |
| Compact | 64 KiB | 13 | 2,166,784 | 13.93 ms |
| Compact | 128 KiB | 0 | 2,117,632 | 14.31 ms |

128 KiB reduces separate files, not enough to infer a broad disk
or speed win (1.7–2.3% fewer allocated bytes before expiry; compact
CPU did not improve). Mixing larger manifests into packs may delay
reclaim after pruning. Keep the default pending lifecycle evidence.
