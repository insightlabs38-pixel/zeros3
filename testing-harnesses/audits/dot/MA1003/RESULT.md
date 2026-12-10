# MA1003: decoded-window cache bookkeeping and policy screen

Pinned integrated DF65/66. Compared independently: exact rolling ghost FIFO, one-lock warm-hit path, and bypass of windows larger than a shard could ever admit. The first two kept exactly the same cache event counts and decoded bytes throughout. All 16,128 signed native requests and two whole executable reconstructions matched; warm representation metadata was primed separately.

Only the ring passed. The 550,000-request ghost rollover trace matched every stock membership decision, with 98.0 → 23.4 MB allocated (−76%) across six rotated pairs. The 2,048-request under-capacity control used the same allocation. Short signed ranges did not fill the ghost roster and showed no allocation change. Direct trace wall moved down in pairs, but signed timing does not establish a general speedup.

The reduced-lock lookup did not improve the signed cache path reliably. Tiny-cache bypass saved 4–6% allocation despite decoding zero cache-fill bytes, but was substantially slower on one ELF lane (1.37× paired), even before pricing joined work under concurrency. Hold both. MA1007 qualifies only the exact ring against an independent FIFO and new signed/native concurrency fixtures.
