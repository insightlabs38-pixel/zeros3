# MA190: Exact allocation for repeated locator rows
A sample of sorted neighboring SHA values dispatches only repeat-heavy
indexes to an exact census. The census sizes primaries and same-length
fallbacks up front, avoiding several backing arrays and a second primary
copy where excess capacity would force trimming. Unique and low-repeat
stores retain the original path. Sampling has no role in identity or
liveness. Pack formats, full proof, order, filters and clash handling stay.

| Actual warm native OpenStore | P | Allocated MiB | Elapsed medians ms, two labels |
|---|---:|---:|---:|
| 256 × 512, 37.5% extra copies | 2 | 26.24 → 15.56 | 25.11/22.72 → 22.96/21.75 |
| Same | 4 | 26.79 → 16.11 | 24.13/22.93 → 19.42/17.21 |
| 128 × 1,024, sparse repeats | 4 | 9.57 → 9.57 | 12.65/13.29 → 13.29/13.87 |
| 256 × 2,048, sparse repeats | 4 | 30.19 → 30.19 | 79.52/76.21 → 83.16/81.41 |

Each build label has 12 samples. The dense store saves about **10.7 MiB
per open**. The controls do not show a latency benefit and the P4 medians
are a few percent slower in some cases. These are phase results from
generated packs, not steady-state memory or a signed service benchmark.

- Synthetic census used 0/1/5/7/15/37/50/90% repeats, 8,191/8,192 threshold
  checks and a million-row scale test. At 37% and 1M rows, the build
  allocation fell 140.31→54.95 MiB; at 0% it stayed 3.29 MiB.
- Canonical checks preserve primary preference, every fallback, clash
  order and bloom bits for identical digests with different lengths and
  physical tiers. The native fixture verifies all 81,920 distinct
  CAS bodies and expected fallback order after reopen.

[Reproduce](REPRODUCE.md). Selection is an allocation improvement, not a
claim about overall service speed.
