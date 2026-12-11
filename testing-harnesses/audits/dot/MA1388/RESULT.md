# MA1388: signed A/B of both LIST allocation changes

Four modes on the same normally recompressed packed objects: neither, manifest scratch alone, response pool alone, and both. Repeated and opaque metadata; unprimed manifest cache and actual HEAD-primed cache; eight counterbalanced rounds. All 128 timed signed response digests and all warm-ups were identical. Data verifies on reopen. Local file data can still be warm when the manifest cache is unprimed.

| Lane | Neither | Scratch only | Pool only | Both | Median wall neither → both |
|---|---:|---:|---:|---:|---:|
| Repeated, unprimed | 1.49 MB | 454 KB | 1.29 MB | 200 KB | 3.71→2.74 ms (8/8) |
| Opaque, unprimed | 2.48 MB | 455 KB | 2.24 MB | 200 KB | 11.62→9.98 ms (8/8) |
| Repeated, HEAD-primed | 369 KB | 373 KB | 131 KB | 135 KB | 0.56→0.58 ms (3/8) |
| Opaque, HEAD-primed | 369 KB | 373 KB | 131 KB | 135 KB | 0.64→0.79 ms (3/8) |

Pool and manifest scratch save different allocations in unprimed reads. In primed reads, only the response pool saves allocation; eager scratch still costs about 4 KiB and wall results favor neither consistently. This exposes a worthwhile control for the next version: avoid speculative scratch on pages whose sampled manifest entries are all verified in cache. This is a workload-stratified measurement, not a new compatibility patch or cold-disk benchmark.
