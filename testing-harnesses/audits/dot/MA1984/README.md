# MA1984 — remote verification streaming tail

Local writer experiment, not a remote throughput benchmark. Applies
ordinary remote object framing to fixed source-derived byte streams.
Full SHA-256 and decoded bundle member records matched for 4 KiB,
32 KiB and >1 MiB write fragmentation in four paired rotations.

| 32 KiB write lane | Median cumulative allocations | Retained tail cap |
| --- | ---: | ---: |
| 16 MiB ordinary pack payload | 11,141,328 → 160 B | 2,351,104 → 0 B |
| 164 KiB short bundle | 541,392 → 178,224 B | 180,224 → 164,172 B |
| 17 MiB bundle, 253 members | 11,171,216 → 1,078,688 B | 2,351,104 → 1,048,576 B |

A single pack needs only its SHA-256, not a trailer. For bundles,
retaining the exact circular suffix avoids copying older data on
the allocation path. The JSON trailer is copied only if it crosses
the wrap. Whole read size and integrity checks remain.
A separate production patch still needs native lifecycle checks.
