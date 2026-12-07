# LR210: when can discard beat a rewrite in grouped logs?

**Complete, physical allocation experiment; no live format change.** [DisCoGC, FAST 2026](https://www.usenix.org/system/files/fast26-bian.pdf) reclaims stale contiguous extents directly and compacts other extents. [Z-LFS, ATC 2025 §4.4](https://www.usenix.org/system/files/atc25-hwang.pdf) separates immutable segment metadata from append-only updates so changed metadata can be recovered separately. [ScaleLFS, FAST 2025](https://www.usenix.org/system/files/fast25-ha.pdf) demonstrates that scalable collection requires pricing scheduling and I/O competition as well as copied bytes. The SOSP 2026 GAZE proceedings link resolved to an inaccessible PDF on this reader, so no full-text claim is made for it.

Transfer question: how many complete physical blocks can even be reclaimed without relocating live bytes? Test 72 disposable synthetic files, 3,000 records each, both metadata-size and mixed-size frames, varying dead fraction, seed and placement. Preserve header/seal and verify every retained record hash after actual Linux hole-punching. There is no power-loss or live-reader test; these synthetic payloads are not valid authority frames nor storage format revisions.

| At 80% dead, medians | Small random | Small one cohort | Mixed random | Mixed one cohort |
|---|---:|---:|---:|---:|
| Allocated space reclaimed | 5.34% | 79.39% | 64.59% | 80.40% |
| Extent operations | 13 | 1 | 274 | 1 |

Small randomly stale records reclaim zero physical blocks at 50% dead in this panel. Mixed random permits much more reclaim but with many more operations; whether it beats a sequential rewrite depends on a filesystem/medium measurement not attempted here. Stock grouped-frame readers expect every referenced frame to remain intact, and full recovery treats interior holes as damage. Never infer that an existing group file can be punched. If pursued, design an authenticated tomb/extent description, keep old readers and fallback behavior covered, and price CPU, writes, retire order and crash windows.

Reproduce using Python 3 on Linux in a writable temporary directory: python3 code/lr210_extent_liveness.py. The harness only punches disposable files it created; unsupported filesystems report -1 after allocation and retain the modeled bound.
