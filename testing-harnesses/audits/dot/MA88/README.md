# MA88: Exact Parquet compression analysis and working-set costs

**EFFECTIVE.** Closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b, lines 125531–126285. [Qualified patch](patches/qualified-after-lr52.patch) after LR52; no wire format, codec admission, window/output limit, or verification policy changed.

| Warm lane, exact native bytes | Control → qualified |
|---|---:|
| PyArrow 1,693-byte Zstd page analyze | 6,757,559 → 457,832 B/op |
| PyArrow same page replay | 2,846,759 → 190,496 B/op |
| Unmodified PyArrow Zstd file encode | 246.07 → 14.02 MB allocated; paired median 0.375× |
| Unmodified DuckDB Zstd file encode | 195.61 → 15.50 MB allocated; paired median 0.461× |
| NYC Yellow-derived Zstd, 218 small pages | 1,237.51 → 70.79 MB allocated; paired 0.428× |
| Same 32,768 NYC rows, 17 larger pages | 222.12 → 75.99 MB allocated; paired 0.848× |

- **Why:** allocation profiling attributed ~65% of short-page analyze bytes to the predecessor/heads model before tuning. Preserve original hash buckets, ring mask and chain order, but defer untouched predecessor slots; use a snug history only as an allocation hint, materializing or growing upon a bad estimate. The Zstd verifier compares streamed replay against the original and checks exact output length; layout tests use byte equality. These figures are cumulative allocation, not peak RSS.
- **LZ4 cold startup:** analysis no longer initializes the Brotli dictionary. A native 5,003-byte payload with exact output allocated 967,240 → 328,384 B on first use; input and recipe identities stayed unchanged. Actual Brotli paths retain their initialization.
- **Separate experiments:** header/payload prefix reuse saved 64 calls / 195,816 source bytes on the small NYC variant, and 8 calls / 14,340 bytes on the large variant, without changing the artifacts. Local elapsed differed inconsistently, so it is not retained. A one-chunk decoded result cache required fresh exact header/payload identity; after the snug patch, it cut NYC ingest to 0.615×/0.643× paired and 48.88/51.06 MB from 70.79/75.99 MB. Retain it separately until request concurrency and peak RSS are priced; no default or source proof changes.
- **Qualification:** 11 producer Parquet fixtures plus two public NYC-derived geometries, 54 exact slice tests, 16 signed results for four unchanged native root recipes after reopen/deep verification, 18 real-page hint controls and a 14-block real-source Zstd frame under five hints. Direct model fallback, short/long comparison writer, cache mutation/refusal, race checks and clean source patch application. Five paired warm trials per principal lane; no fleet latency or storage reduction claim.

[Reproduce](code/run.sh), [raw paired observations](raw/timed.txt.gz), [summary](raw/summary.tsv), [exact source receipts](raw/exact.txt.gz). MA89 resumes at DF40 line 126286, Parquet decoder and exact range replay.
