# MA4990: bounded names-only remote due scan

The isolated stock-derived selector and 128-name batches matched all 13
actual filesystem and time cases, ordinary and race. Checked missing
directory, live sidecar/stub, retired marker, stubless sidecar, grace,
first activation and explicit recheck. Four interleaved ordinary timings:

| Actual ext4 directory | Stock → names elapsed | Stock → names allocated |
|---|---:|---:|
| 32, no markers | 12.0 → 9.1 μs | 3.82 → 1.77 KB |
| 4,096, no markers | 2.17 → 1.11 ms | 568 → 209 KB |
| 4,096, 192 live sidecars | 2.52 → 1.79 ms | 656 → 291 KB |
| 4,096, 192 live and one retired marker | 2.73 → 0.59 ms | 656 → 32 KB |
| 16,384, no markers | 9.06 → 4.93 ms | 2.50 → 0.83 MB |

The early-hit result depends on actual directory iteration order. This is
warm filesystem probe evidence, not whole maintenance throughput. Preserve
the authoritative collector, its strict probes, protected roots and
deletion checks. Qualify with real signed lifecycle before selecting.
