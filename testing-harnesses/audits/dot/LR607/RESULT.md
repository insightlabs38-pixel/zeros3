# LR607: A smaller dictionary-match screen can cost extra exact probes

[ZOR Filters (SEA 2026)](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.SEA.2026.24),
§§1–2, separates screen footprint, locality, and collision costs.
[Mandarapu and Kunkunuru (2026)](https://arxiv.org/pdf/2606.18138)
study allocating a limited filter budget across LSM runs; their I/O model
does not apply to ZeroS3's one-bit RAM screen. [Set Parameterized Matching
(CPM 2026)](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.CPM.2026.36),
§2.7, reiterates constant-time rolling hashes, but this experiment keeps
the incumbent hash and requires an exact byte comparison on every match.

On top of MA1836's bitmap, compare the fixed 128 KiB screen with 32 or 8
bits per available context window (power of two, clamped to 128 B–128 KiB).
All 54 tests agreed on exact byte coverage, absence and record-joint
results; the filter never authorizes a match.

| Control | Fixed | 32 bits/window | 8 bits/window |
|---|---:|---:|---:|
| ~3 KiB Go-source screen | 128 KiB | 16 KiB | 4 KiB |
| Exact-table probes on that panel | 93,824 | 103,320 | 129,000 |
| ~32 KiB Go-source screen | 128 KiB | 128 KiB | 32 KiB |
| Exact-table probes on that panel | 185,648 | 185,648 | 204,518 |

For the source-derived small-context panel, the 32-bit screen saved
112 KiB and raised median helper time about 17%; the 8-bit screen had
more probes. Tiny joint-only input saved ~131 KiB with no exact probes,
but it is not yet a native workload result. Counts on fully covered
records also reflect early-exit concurrency. No general filter-size or
format change; keep exact grouping and native effects separate.

Reproduce using MA1836's generator first, then this generator and test,
the pinned DF79 engine, and LR596 corpus.
