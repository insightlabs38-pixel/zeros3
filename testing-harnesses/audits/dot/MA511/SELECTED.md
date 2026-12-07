# MA511: select frame-sized Zstd state on the exact MA510 overlay

The read-side allocation change applies to verified complete Parquet-internal Zstd modeled frames when their decoded extent is known, no more than the formal window, and at most 128 KiB. Generic Zstd accounting, modeled decisions, real frame validation, and storage bytes are unchanged. Apply the [MA502 patch](../MA502/ma502-zstd-frame-extent.patch) to the verified MA510 source; the [published chain](../RECENT_DF50.md) specifies both exact SHA-256 values.

32,256 byte-checked physical 1/4 KiB reads in four matched ABBA processes, four authentic native files across DuckDB and PyArrow. Matched original, native root, recipe, selected-offset digests and geometry. Eight modeled lanes allocated 77.8–89.7% fewer bytes. Same-lane process CPU fell 24.9–63.8% across the 16 individual pairs. Selected 4 KiB medians:

| Real native case | Allocated B/read | CPU median |
|---|---:|---:|
| DuckDB HAR16 | 4,100,978 → 423,654 | 1.006 → 0.383 ms |
| DuckDB HAR128 | 3,134,674 → 563,597 | 0.722 → 0.376 ms |
| DuckDB repository | 4,799,076 → 704,424 | 1.270 → 0.589 ms |
| PyArrow repository | 4,155,583 → 923,957 | 1.164 → 0.866 ms |

The six no-model lanes held allocated bytes to within 1 B/read. Their CPU was mixed: approximately −19% to +17% per pair, including the 4 KiB PyArrow control +8%/+17%. Imprecision appears in the independent same-binary controls too; see [MA506](../MA506/RESULT.md) before inferring any unaffected timing effect. Do not combine percentage gains from different ablations or infer whole-object/S3 p95.

The focused native suite includes regenerated and independently checked producer identity, all 17 unchanged recipe witness lines, standalone Zstd ablations, actual generated multiblock controls around the extent limit, SST, Parquet replay, stream capacity and late-error checks. The target race, vet and standalone single-file build passed. The first two-way evidence is archived here; decode .gz.b64 receipts with base64 -d | gzip -d.
