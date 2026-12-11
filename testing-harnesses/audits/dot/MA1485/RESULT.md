# MA1485: remove the heap allocation on a successful dictionary hit

Compiled output for the incumbent dictionary resolver showed a 32-byte allocation upon entering the callback, before the cache map lookup. The final diagnostic formats a slice of the digest parameter, making that parameter escape even when the diagnostic is unused. Format a six-byte value instead. It produces the same lowercase hex in all 256 display controls without retaining the digest. Cache locks, entries, miss proofs, and format are unchanged.

Native benchmark on the same 18 warm-hit cells as MA1482: all cells went from 32 bytes and one allocation to zero. Median paired time ratios from three brackets span 0.486–0.971×, in a hit-only benchmark. No end-to-end throughput claim. Also verified 100 concurrent signed cold/warm preset reads on two fixtures with full check paths intact. Independent final producer-stamped patch, race and Linux builds are a separate qualification (MA1487); this diff is the measured one-line experiment.

Reproduce with the same DF71/72 baseline, MA1482 hit harness and the supplied signed test. The paired transcript includes each binary/orientation.
