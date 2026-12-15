# MA3716: one pass avoids checked page rereads

Both segmented plans matched every ordered row of the actual sealed
65,536-row history and kept the journal unchanged. Native race checks
repeated the exact comparison on a smaller sealed history. With no
namespace page cache, the 1,024-row segment arm kept 256 checked page
reads, versus 510 for exact capacity reservation. It used 27.36 MB
cumulative Go allocation, versus 51.71 MB stock / 24.69 MB two-pass.
Its 12.79 ms median in the eviction-hint arm beat both stock controls
in five of five pairs; unhinted beat both stocks in three of five.

At 16 MiB, two-pass reservation kept 256 checked pages and used less
allocation (18.48 vs 27.40 MB) and elapsed time than one-pass in the
medians. It remains the better tested fit at this app cache setting.
The two segment sizes have nearly identical allocation; smaller cap
is the cleaner candidate for a guard with no physical-I/O assumption.

All 1,530 pages in the live 6.27 MB checkpoint were resident immediately
before every dense arm, including after DONTNEED; read_bytes stayed
zero. These tests establish warm-kernel-cache time and checked page
counts, not cold reads or disk savings. The standalone device control
from MA3704 remains valid but cannot reclassify an engine run.
