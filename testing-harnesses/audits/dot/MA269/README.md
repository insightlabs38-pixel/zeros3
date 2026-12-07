# MA269 complete: account for retained JSON arrays, not trailing metadata

**EFFECTIVE, selected exact overlay.** The legacy canonical JSON scanner reserved digest and offset arrays based on all remaining bytes, including metadata after the chunk list. It also estimated a roughly 100-byte minimum row, causing otherwise narrow arrays to grow and keep extra capacity. The exact scanner measures the end of the candidate array for allocation only, computes the canonical minimum row width, and still parses and validates every row. Noncanonical records still use the original standard JSON fallback. The cache now charges the allocated capacity of the digest and offset lanes rather than decoded length.

| 112 loaded legacy manifests, 16 refs | Native retained heap old → selected | Retained digest+ends capacity |
|---|---:|---:|
| 64 KiB metadata per manifest | 10.43→7.46 MB | 3.01 MB→71.7 kB |
| 256 KiB metadata per manifest | 41.95→29.49 MB | 11.82 MB→71.7 kB |

Heap is median post-GC increment while identical typed manifests stay alive. Not RSS, wire bytes, or a claim that these metadata sizes are typical. Seek-first-close passed twelve JSON shape cells. A reverse marker search took 1.4–1.8× in several wide-tail cells; kept as negative comparison. The selected route also reduced cumulative allocations in the 16K-ref tight-tail cell; not a promise of universal elapsed gain.

Oversize admission tests prevent a large backing array with one logical row from being undercharged. Cases include no close, irregular spacing, duplicate chunks members, legacy and binary golden/mixed replay, root reachability and native ranges. Composed normal/race, standalone build and vet passed; DF45 identity unchanged. No format or cache-policy changes.
