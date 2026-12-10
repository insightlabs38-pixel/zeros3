# MA1037: streaming bounded window-index anchors

Integrated DF65/66 097a411. Advance the bounded-queue candidate to native clean qualification (MA1038). Producers reuse per-worker anchor scratch, consumer inserts every candidate in original byte order. Independent relative-offset and 16-byte roll table ablations.

| 48 MiB input | Workers | Stock→selected sampled incremental heap | Allocated bytes |
|---|---:|---:|---:|
| Git TAR | 1 | 48.3→18.8 MB | 65.9→18.8 MB |
| Git TAR | 4 | 53.3→24.7 MB | 69.0→24.7 MB |
| Unrelated random | 1 | 61.4→18.8 MB | 73.4→18.8 MB |
| Unrelated random | 4 | 67.2→24.7 MB | 76.5→24.7 MB |

- Same retained 16 MiB table and accepted slots, same base read bytes, same checksum. Heap is sampled Go heap over the immediate baseline, not peak RSS; it includes the table. Core reduction comes from no longer waiting for the entire scan before inserting; 32-bit chunk-local positions cut incremental heap further. No growth with total chunk count in the pending-anchor set.
- File-backed Git TAR benchmark (26 MiB; hot cache): allocated ~39.1→16.2 MB. Selected median ~49 ms, unchanged arms ~56 and 71 ms. Single-worker Git memory timing did not improve consistently; do not claim universal throughput improvement.
- Multiple alignment/window and worker cases, zero/short base, repeated input, known or computed SHA, byte-identical coded windowed records and ordinary short-read propagation passed. Scoped race run passed. Native authority and independent holdout qualification still separate.
