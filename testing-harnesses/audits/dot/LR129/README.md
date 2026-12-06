# LR129: Cheaper negatives, more expensive builds
**No engine change.** The upstream BinaryFuse8 reference uses slightly
less memory and substantially reduces cold misses through the exact
locator. Its construction and scratch costs are much larger, and it
cannot take the incumbent's same-geometry OR merge shortcut.

| 1,048,576 keys, two independent digest sets | Blocked Bloom | BinaryFuse8 reference |
|---|---:|---:|
| Retained bits/key | 10.0 | 9.0 |
| False positives, all absent | 1.26–1.29% | 0.38–0.41% |
| False-positive-aware lookup, ns/query | 20.5–22.6 | 12.5–12.8 |
| Build allocation, MiB | 1.25 | 32.76 |
| Build median, ms | 14.3–14.6 | 53.5–99.0 |

Each reported query still performs full digest equality on a possible
hit. With 20% present keys, the lookup timing advantage did not hold
for both 1M-key inputs. These are in-memory test phases, not disk savings
or remotely observed S3 timings.

- A reusable upstream builder plus a necessary immutable clone reduces
  incremental build allocation to 1.125 MiB; it keeps about 32.76 MiB of
  prepared scratch plus any live output clones. Rebuilding still takes
  tens of milliseconds. The incumbent reused equal-sized Bloom geometry
  and merged a 1% addition at 1M keys in about 1.2 ms.
- Classic XOR8 was faster than Bloom for misses but used 10.4 bits/key
  and substantially more build scratch. Our first segmented prototypes
  failed to peel at their capacity settings. That is not a failure of
  the upstream algorithm; the reference built and passed all tests.
- Two-choice block placement increased measured false positives and
  lookup time in this approximation. Early four-word rejection kept the
  exact Bloom answers and improved the 131K-key negative lane from
  14.1–14.9 to 10.3–10.9 ns. It was mixed at 1M. Qualify this narrow
  variant separately through scalar and interleaved native lookup.

Only revisit the static reference first for stable, long-lived levels
with millions of negative probes before rebuilding. No dependencies
or formats in the engine changed, and no false negatives were observed.
[Sources](SOURCES.md) · [Reproduce](REPRODUCE.md).
