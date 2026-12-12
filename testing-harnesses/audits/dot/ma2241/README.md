# MA2241: Offload singleton upload buffer, 2 MiB vs 4 MiB
Tested on the read-only DF81 engine `35aa81b3156f777d4d929b35fd3ea93998caff60`.
Four interleaved arms: original, bounded 2 MiB singleton, plus bounded 4 MiB multi-pack
bundle, then the same bundle policy with 4 MiB singletons. Five rounds each on
nginx and zstd, three on curl. Actual single PUTs, independent full origin readback,
and reopen checks of current and historical gzip bytes. The archives are the
pinned gzip corpus in the test runner; no recompression or size-derived fixture.
All 52 applies passed exact artifact and payload comparisons.

| Lane | Bounded 2 MiB with bundles: local bytes | 4 MiB singleton: local bytes | Buffered objects (4 MiB) | Total allocation churn vs original, 4 MiB |
|--|--:|--:|--:|--:|
| nginx | 4,942,879 | 4,942,879 | 2/2 | 14.16 vs 9.04 MB |
| zstd | 37,808,720 | 9,452,740 | 4/4 | 13.78 vs 14.43 MB |
| curl | 67,159,036 | 29,553,639 | 3/4 | 29.37 vs 28.37 MB |

The local-byte consequences are deterministic; raw logs are authoritative for
exact values. zstd local calls dropped 748 to 4, curl 1,299 to 331. The fourth
curl object remains a fallback control. Independent origin verification bytes,
range reads after reopen, and on-disk publication artifacts were unchanged.
Local bytes are logical read bytes, not device traffic; malloc churn is not peak
RSS. Warm localhost wall medians are exploratory and do not establish a speedup.
nginx’s bundle arm has substantially higher allocation churn; a separate clean
threshold patch needs live-heap/pressure checks, not just a smaller read count.
