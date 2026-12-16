# MA4266: validate all Parquet pages, build explicit layouts only where read

One pristine DF110/111 producer stamp combines the previous bounded-reserve
parser with scoped allocation suppression for a valid nonempty partial
range. The skipped pages still validate every encoded run header and
count, pad extent, structural field and role. They do not unpack padding
or allocate output slices. Whole, empty and invalid ranges, expansion,
unscoped serialized helpers and format bytes keep the established path.

| DuckDB fixture | Eager MA4244 | Scoped footer | Scoped typed page |
|---|---:|---:|---:|
| 192 columns | 10,211 | 4,067 | 4,071 |
| 768 columns | 13,095 | 6,951 | 6,955 |

These are direct allocation calls per parse, not signed CPU or endpoint
latency. Ordinary and race lanes compare signed exact replies and every
overlapping materialized segment; narrow, cross, whole, zero and concurrent
requests hold. They also compare 990 exact malformed/boundary pad outcomes,
Arrow Brotli, LZ4 and nested replay, and clean Gzip fallback. Both Linux
builds and exact forward/inverse pass. Re-run realistic signed timing
before making an end-to-end CPU claim. Apply this or the earlier Parquet
parser bundles in isolation, not stacked.
