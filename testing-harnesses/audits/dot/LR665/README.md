# LR665: copy-local windows as a dictionary search frontier

[LoopDelta](https://www.usenix.org/conference/atc23/presentation/zhang-yucheng)
uses locality to reduce the cost of selecting and fetching bases in backup
storage. The related [2025 TOS paper](https://mingzhe-zhang.github.io/publications/tos2025)
develops related inline deduplication machinery. Here locality tests a different
hypothesis: whether the copies already chosen by ZeroS3 point to useful *frame
dictionary* windows, avoiding a scan of all six-gram positions. This is not a
reimplementation of those backup systems. [MedFS](https://www.usenix.org/conference/fast25/presentation/wu)
targets inline filesystem metadata and does not justify changing this envelope.

Pinned engine `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Four held archive
members per curl, nginx and zstd family, with three older versions available
as bases. The local probe scored each base by bytes copied in the frame,
then used one 32 KiB window around the longest copy for at most two bases.
All 96 encodes restored exact bytes with the stock decoder. The table totals
actual envelopes only, not physical space or complete-store CPU.

| Incumbent | Native bytes | Local-only bytes | Local wall ratio | Native + local bytes |
|---|---:|---:|---:|---:|
| Contiguous window | 27,991 | 28,124 (+0.48%) | 0.517 | 27,931 |
| Three dictionary candidates | 27,763 | 28,124 (+1.30%) | 0.308 | 27,747 |

The largest local-only regression was 6.37% for one curl member. Fully
disabling dictionaries raised pooled outputs to 33,207 bytes. Keeping all
stock candidates and adding local alternatives was slower (1.32–1.45 median
wall ratio), so do not run both unconditionally. Keep local-only experimental:
the speed/size curve merits an untouched, full planner and expiry/reclaim
holdout before any policy or format decision.
