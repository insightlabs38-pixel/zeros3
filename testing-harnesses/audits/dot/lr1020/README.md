# LR1020: verify OS residency before labeling a range test cold

The November [replicated tabular benchmark §III-C](https://arxiv.org/html/2611.10398v2)
uses per-file eviction on Linux. [Linux documents the hint](https://man7.org/linux/man-pages/man2/posix_fadvise.2.html)
as advisory; [mincore](https://man7.org/linux/man-pages/man2/mincore.2.html)
provides a residency snapshot, not a backing-device observation. This
check concerns only owned 4 MiB scratch files on two filesystems, no global
cache drop and no credentials or existing data.

| Immediately before isolated 4 KiB read | Resident out of 1,024 |
|---|---:|
| ext4, clean file with no mapping held, after hint | 0 |
| ext4, mapping deliberately touched and held, same successful hint | 1,024 |
| tmpfs, no mapping held, same successful hint | 1,024 |

Five fresh runs matched all six cases exactly. The ext4 cold control
then had exactly one resident page after 4 KiB random-advice pread, and
1,024 after whole-file read. All range and whole hashes were exact.
For future native I/O timing, use verified self-owned fresh ext4
copies and qualify residency rather than relying on fadvise success,
cache configuration, or a process reopen. This is not a pressure,
latency or physical-media result and does not re-label past counters.
Reproduce on Linux from an ext4 working directory: `python3 lr1020/probe.py`.
