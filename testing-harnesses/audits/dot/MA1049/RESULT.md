# MA1049: page-view FIFO ring and last-hit routing

Hold for native attribution. Integrated DF65/66 097a411. Two independent map/last-hit changes plus an in-place FIFO ring. Exact requested offsets, returned bytes, outputs and ordinary read errors matched (including eviction of the most recently visited FIFO victim).

- At capacity 32, churn ring 593→529 KB total allocation and 171→47 events with identical source I/O. Random 588→529 KB; neighborhood controls smaller. Isolate the ring if native restore heap profile justifies it.
- Last-page pointer made same-page/linear micro-copies ~17–18% faster, but did not help random and the stack was ~45% slower in one random median versus first control. Lazy map alone not worth changing the main path. No production patch.
