# MA443: defer bitpatch source scratch once per frame

Keep a separately validated digest-keyed layout, but borrow no source cache for raw frames. Before replaying a frame whose program can COPY, allocate the ordinary source table once if needed. This preserves the cheap inner COPY path, source reads and authentication, and returns whole/range/seam bytes unchanged. No pooled retained body references or wire changes.

The original ordered run showed a COPY slowdown even after moving the decision out of the inner loop. A counterbalanced ABBA session on one native process used 28 paired batches per lane. COPY had median paired ratio 1.015; raw-only ratio 0.814, winning in 26/28 pairs. Raw 4 KiB allocation fell 139,360 → 41,056 B/op; COPY allocation stayed the same. The synthetic native fixtures exercise cases, not their production prevalence. The independent paired result is stronger than the ordered throughput diagnostic, but no overall bitpatch latency claim is made.

Apply after MA444. Use the fixture helpers from MA428/429 and MA430, the raw read comparison from MA442, and the paired test here. Native source-work/bytes, GF2 authority, GF8 bounds, DF45, focused race, standalone vet/build and full exact reconstruction passed.
