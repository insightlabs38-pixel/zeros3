# MA305: Full signed ListObjectsV2 impact of the XML encoder

**Measured; no new default.** One loopback server with 1,031 real signed PUTs,
identical content and mixed ASCII/Unicode directory keys. Switched only the XML
writer. Every timed signed response matched the stock bytes. Warm cells
populate the manifest cache via HEAD; purged cells clear it before each request
(the OS filesystem cache is not cold). No physical media or network claim.

| Page | Manifest cache | Median paired candidate / stock | A/A |
|---|---|---:|---:|
| Empty | warm | 1.363 | 1.093 |
| 128 contents | warm | .677 | .915 |
| 128 contents | purged | .720 | 1.032 |
| 1,000 contents | warm | .653 | 1.008 |
| 1,000 contents | purged | .725 | .916 |
| 1,000 mixed contents/prefixes & URL | warm | .732 | .993 |
| 1,000 mixed contents/prefixes & URL | purged | .827 | 1.005 |

The empty result is noisy: arm medians respectively 122.5, 117.5 and 130.9 µs
in a mostly HTTP/signing-sized interval. Do not claim a speedup there.
The 1,000-object warm median pair is about 2.03→1.26 ms by arm medians, not the
3.3× encoding-only gain. End-to-end process allocations are approximately
neutral: receiver buffering plus common namespace/manifest work dominates.

The missing-manifest fixture first used the default packed small-object path,
so the attempted loose-file move could not run. Corrected test explicitly uses
loose manifests and requires identical failure XML, no early 200, whether
the missing manifest is first, middle, or last. Initial receipt is preserved.
