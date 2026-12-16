# MA4482: one-pass dispatcher preserves a real three-gap recipe
The table starts as the actual 40,000-row DuckDB wide fixture. Move 40 exact Bloom wire blobs into three separate 172–176 KB gaps, rewrite only metadata addresses, and confirm four independent DuckDB queries match the input (whole aggregate, positive probe, negative probe). This is a transformed valid fixture, not attributed to an Arrow producer.

| Writer | Bytes for 40 whole filters | Bytes for 40 header probes |
|---|---:|---:|
| Pristine | 7,967,541 | 7,967,541 |
| Scan-per-gap MA4472 | 1,541,944 | 1,541,944 |
| Indexed dispatch MA4480 | 1,541,944 | 1,541,944 |

Across each arm 80 signed native ranges and the whole object were exact, ordinary and race. Both candidate recipes are byte-identical by SHA-256 (70fa6293…); the pins, relocation logic and wheel hashes are included. This independently exercises actual multi-gap routing; no default, WAN or ingest speed claims. Parquet format schema is retrieved at the exact blob pinned in run.sh and the recovery checkpoint.
