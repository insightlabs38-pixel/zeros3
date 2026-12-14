# LR888: Neutral cache probes can trade optimizer reuse for serving hits

[SIEVE](https://pdl.cmu.edu/PDL-FTP/Storage/nsdi24-SIEVE_abs.shtml)
and [MOST](https://www.usenix.org/conference/fast26/presentation/tu)
frame why reuse and interference need separate measurements.
Model the actual DF96 CLOCK reference bit, swap-last ring, direct
door and foreground admission feedback on one shard. Separate
only feedback, only recency, both, or neither. Background never
admits in any arm. Test both the engine's scaled door size and a
fixed 64-slot door as a collision stress control.

At capacity 64 with the scaled door, the 8,192 foreground /
32,768 background requests per case give:

| Trace and arm | Foreground misses | Background misses | Admissions |
| --- | ---: | ---: | ---: |
| serving shift: stock | 1,554 | 512 | 1,382 |
| serving shift: feedback only | 1,544 | 512 | 871 |
| serving shift: recency only | 847 | 14,438 | 694 |
| serving shift: both | 831 | 14,485 | 388 |
| large sweep: stock | 6,231 | 1,208 | 2,768 |
| large sweep: feedback only | 6,199 | 2,162 | 540 |

Heavy overlap and completely disjoint work tied at the scaled
64-chunk-capacity configuration; the fixed-door control changed
some outcomes. At capacity 16, neutral recency hurt foreground
sweep misses (6,271→6,396), and improved the shifted trace
(1,197→58), sharply increasing background misses. No universal
no-touch rule follows. Test feedback-only separately on a real
workload and price the background cost, not just serving misses.

All 96 arms checked their exact per-lane request accounting.
Synthetic warm-up, unit-sized rows, no TTL expiry, races, or I/O.
These are policy counts, not elapsed time or allocation
measurements. Reproduce with `python3 lr888/clock.py`.
