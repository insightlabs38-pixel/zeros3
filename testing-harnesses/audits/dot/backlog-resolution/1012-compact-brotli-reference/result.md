# 1012 — compact Brotli commands overturn 642's negative size result

Exact DF171 source with one test-only telemetry hook. Three actual Arrow/LogHub Parquet source files, whole-native source SHA/content reconstruction passed independently. 178 actual Brotli pages; 63 meet ordinary one-final-compressed-block native predictor geometry. Every compact decoded command struct in all three representations exactly matched the original producer command struct, and all 189 regenerated page payloads and independent decoded bodies were byte-identical. Zero eligible command reconstruction failures.

| Corpus | Eligible / all pages | Exact original compressed payload | 642 five fields | Interleaved compact | Column compact | Column best compression | Winning best-column pages with 16 B framing |
|---|---:|---:|---:|---:|---:|---:|---:|
| small | 3/10 | 680 | 852 | 520 | 504 | 485 | 2 |
| large | 46/120 | 88,473 | 118,945 | 79,719 | 70,869 | 68,091 | 41 |
| mixed | 14/48 | 78,362 | 133,980 | 73,311 | 69,369 | 66,838 | 12 |

Using only the best-column variant where payload plus illustrative 16-byte framing beats direct original storage, per-page fallback totals 520/68,793/67,043 B vs raw original 680/88,473/78,362 B, saving 23.5%,22.2%,14.4% on these specific eligible pages. Best of all three variants with same framing is 519/68,786/67,043 B. Single-pass cumulative encode-from-commands wall (not a balanced benchmark, excludes source acquisition) best-column 0.134/5.828/8.070 ms. This establishes real compact sidecar feasibility, unlike 642. Crucially these are not whole-file storage savings: existing native tiny recipes already recover most physical compression with expensive replay, and original exact compressed-page caching has lower read cost and independently different dedup economics. Sidecar stored bytes must be priced using actual native CAS records, dependencies, physical read and cache workload, plus additional identity/format framing, and tested on fresh holdouts before deciding any feature. No production format or policy changes.
