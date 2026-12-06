# LR75 active checkpoint: real trace and matching native fetches

Base: MA123 on closed DF43. Signed baseline 216 independently range-verified HTTP responses (three trace captures), 2,142 get calls. Authentic pack corpus: 144 request-private contexts × 19 byte-verified decode calls, 5,472 window requests. No within-context overlap in these groups. Every cumulative stock read/byte prefix matched the simulator; the first two physical geometry changes also matched exactly at every prefix. These are application-visible pack read counts, not hardware timings.

A forward 128 KiB start reduced signed pack bytes to 50.5–52.3% and calls to 60.4–60.9% of baseline, but the physical reverse cohorts disproved a safe default: 55.7–57.7% more bytes and 68.9–72.7% more calls. Page-rounded forward had the same issue. The simulator's directional 64 KiB placement anchor is a follow-up; no promotion pending independent files, native qualification and the reverse result. Neither exact-size reads nor weak hindsight is a replacement policy.

The gzipped tables contain anonymous request and pack IDs, geometry and actual counters. Decompress them before passing to the scripts. Code, tested constant-geometry patches, and causal follow-up prototype are preserved. The last patch is in qualification, not an installed recommendation.
