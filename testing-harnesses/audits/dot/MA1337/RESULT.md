# MA1337: eviction request alone does not establish a cold result

This uses the same exact sampler comparison after requesting
POSIX_FADV_DONTNEED on each owned fixture pack, not a whole-system
cache flush. Both modes stayed exact on probe values, sampled
payload bytes and budget behavior.

Every `/proc/self/io` read_bytes delta was zero, so the experiment
does not establish a physical cold-read comparison. In these
pairs, the dense 65,536-entry index still used 5,009,248 →
692,208 allocated bytes but median wall time was effectively
flat (5.62 → 5.70 ms). The 2,048-entry case saved about 38%
allocation and favored streaming in 5/7 timing pairs; the 128-entry
case used more allocation. No cold-device traffic or performance
claim is made. The next receipt explicitly measures page residency
before and after each sample.
