# MA3051 · Exact six-byte anchors held on matched lookup

All 8,388,608 cells, match layouts and fallback controls were exact.
Build allocated 25% less at the tested sizes but spent 8–18% more
CPU on the paired medians. Several controlled-edit loc=0 lanes
used 23–46% more lookup CPU; the effect repeated in the pairs even
where stock timing was spread out. Keep wide cells for default use.
The windowed reader and recycled tables were never changed.

LR844 models a separate four-byte hot column plus two-byte high
tag column. MA3061 tests that design without weakening the full
tag check or repeating the interleaved layout.
