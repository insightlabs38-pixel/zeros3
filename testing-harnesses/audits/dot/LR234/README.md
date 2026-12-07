# LR234: verified small-basis layout, actual range cost

LR230 counted source bytes, and LR231 verified shared layout on disk. This native test times the ordinary served reader against the authority chain in the same exact release pairs. It checks every resulting range and rejects fallback. Three counterbalanced passes per family and regime use 128 identical deterministic offsets per lane; warm lanes prime 32 offsets. The process-cache-cold arm disables shared chunk caching and clears the parsed representation cache before each request. OS page caches are not flushed. The table takes medians of the three per-pass medians/p95s. Allocation is amortized total process allocation per measurement window, not retained bytes.

| Family/cache | Basis | p50 ms | p95 ms | Amortized B/read | Total allocated store B |
|---|---:|---:|---:|---:|---:|
| Lua cold | CDC | 2.315 | 3.696 | 1,277,599 | 471,040 |
| | 32 KiB | 2.262 | 3.697 | 952,969 | 475,136 |
| | 8 KiB | 2.349 | 3.892 | 940,251 | 479,232 |
| Lua warm | CDC | 1.749 | 3.044 | 1,049,793 | 471,040 |
| | 32 KiB | 1.640 | 2.876 | 818,375 | 475,136 |
| | 8 KiB | 1.624 | 2.852 | 757,322 | 479,232 |
| nginx cold | CDC | 3.393 | 4.873 | 1,881,560 | 1,388,544 |
| | 32 KiB | 3.163 | 4.421 | 1,582,084 | 1,392,640 |
| | 8 KiB | 3.195 | 4.084 | 1,271,973 | 1,417,216 |
| nginx warm | CDC | 1.022 | 1.976 | 1,120,647 | 1,388,544 |
| | 32 KiB | 0.883 | 1.587 | 804,061 | 1,392,640 |
| | 8 KiB | 0.889 | 1.983 | 651,383 | 1,417,216 |

The nginx 8 KiB lane saves 32% cold and 42% warm allocation, but cutting source bytes by 82% does **not** translate to an 82% speedup. It had one very noisy warm p95 pass (15.93 ms); 32 KiB nginx warm p95 was 1.52–1.68 ms across all three, compared with 1.91–2.08 ms for CDC. Lua warm improves modestly and its cold tails are noisy. Use 32 KiB as the near-term comparison for reasonable index/latency tradeoffs; keep 8 KiB a useful cold/memory variant, not a default. Native range measurements are local, single-threaded and lack signed transport or media latency.

Reproduce on the MA443 overlay with LR222 sources, the LR232 compiler helper, and the included test: `LR222_INPUT=… go test -count=1 -run '^TestLR234AuthorityBasisRangeCost$' -v`.
