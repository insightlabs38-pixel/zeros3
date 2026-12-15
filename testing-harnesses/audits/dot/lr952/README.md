# LR952: variable-sized verified extents under two request caps

[Size-aware replacement, October 2026](https://arxiv.org/html/2610.21035v1)
separates byte and object objectives (§§2.1, 7). [Caching for Dollars,
June 2026](https://arxiv.org/abs/2606.20539) motivates an explicit
weighted offline reference. [Hit ratio vs throughput, 2026](https://link.springer.com/article/10.1007/s11134-026-09986-1)
discourages treating hits as a CPU/throughput result. None of their
policy gains are extrapolated here.

An eight-size, four-slot/256 KiB trace model (160 cells) charges
miss bytes, includes three observed MA3930 retained extent sizes,
and compares exact subset-state offline lower bound, current
stop-at-first-no-fit, skip-and-try-older, and second-touch for large
extents. Skip improves 55, ties 105, losses zero (best −774,144 B);
second-touch improves 32, ties 78, loses 50 (worst +360,448 B).
Current stops short of the offline bound in 110 cells.

For this fixed observed stream, the stop-at-first candidate list is
always a prefix of skip-fit's list. Induction: a hit moves the same
item to the front (if it was absent in the shorter list it is inserted
there); a miss inserts it in both. Both traverse or keep the same
fitting prefix until the shorter policy stops. Skip may keep extra
older entries, never exceeding either cap. Exhaustive depth-8 over
four sizes checked 87,380 transitions. It may retain more resident
bytes, and live prefetch/replay sources can alter the stream. No
aggregate latency/safety/prevalence claim. The next native holdout
varies base sizes and exact signed multi-frame topology.
