# MA1394: signed A/A calibration for gated URL rendering

Stock against itself (A/A), and stock against MA1392's fused dense/tail gate (A/B). Three shapes, 1/4 clients, nine counterbalanced rounds. All 4,320 timed signed XML digests and lengths were exact. Counters are GC cycles observed inside each timed batch; they describe the process, not individual requests.

- Dense escaping at four clients: A/B 3.20→1.29 MB allocated and median round p95 16.51→10.05 ms (9/9); timed batch GC counts 282→148. A/A p95 14.86→15.56 ms and similar GC counts (283 vs 288). The targeted effect exceeds this run's calibration spread.
- Safe-tail had effectively unchanged allocations, and timed changes were comparable in magnitude to A/A. Short ASCII at four clients had A/B p95 2.68→2.99 ms (4/9) and mean wall per completion 0.384→0.408 ms (5/9). A/A p95 2.95→2.85 ms (4/9), with mean falling 0.413→0.371 ms even with identical code.
- The earlier 0/7 short-ASCII throughput result did not reproduce, but the ordinary controls still don't give a robust no-regression case. Keep the dense escape win documented and the fused implementation experimental; do not select a general URL sizing/encoding default yet.
