# LR603: separate the raw verifier's allocation win from backing I/O

Native DF79 with the MA1823 ablation. On x86-64 Linux/ext4, after constructing a 768 × 64 KiB pack and its durable live subset, compare unchanged cache state against a file-specific `POSIX_FADV_DONTNEED` on the generated source pack. No machine-wide cache clearing. Four order-rotated arms in two repetitions of independent or Go-source-derived payloads. The process's Linux `read_bytes` counter covered the same exclusive repack as Go allocated bytes and process CPU. That counter reflects I/O charged to this Linux process, not device IOPS or remote SSD time.

| Fixture | Cache condition | Allocated stock → scratch | Charged bytes read |
|---|---|---:|---:|
| Independent | Resident | 88.85→46.39 MB | 0 in either arm |
| Independent | Source advised out | 89.11→47.18 MB | ~50.3 MB either arm |
| Source-derived | Resident | 88.72→46.39 MB | 0 in either arm |
| Source-derived | Source advised out | 88.72→46.52 MB | ~50.3 MB either arm |

All sixteen repacks copied 576 records, wrote exactly 37,787,984 bytes and restored all 48 signed samples. CPU and elapsed time varied substantially between pairs; allocation savings held even with backing reads, and did **not** reduce disk bytes. This separates an application allocation gain from an I/O or latency promise, as suggested by [Behind a Simple Read](https://arxiv.org/pdf/2610.10137). No engine or cache-policy changes.

Reproduce on disposable pinned DF79 with MA1815 + MA1823 generators, this test, the LR596 corpus, Linux x86-64 ext4 **GOTMPDIR** and `go test -short -v -count=1 -run '^TestLR603RawScratchIOControl$'`.
