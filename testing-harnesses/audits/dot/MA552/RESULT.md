# MA552: contiguous short PLAIN string reads save 50–60 KB on four inputs

**Native isolated candidate; composed and signed checks still required.** The tested patch is against MA541 (not MA549); exact candidate in [source.sha256](source.sha256). Four two-writer catalog encodings, five physical controls, 46,656 matched exact physical reads with equal input/representation/recipe identities, and nine direct cursor controls (including empty/short/bound). The 17 unchanged producer witnesses matched aggregate a0597f077b95432f514ea37fd8cd61762e18645f8f2bb68191efe751f4f9f1c5. Existing parallel Parquet and SST replay suites passed. First diagnostic used the wrong test environment for the existing six-frame MA504 corpus; the corrected same-binary run included it and passed.

| Actual PLAIN catalog | B/read removed at 1KiB | B/read removed at 4KiB |
|---|---:|---:|
| curl / PyArrow | 50,058 | 59,157 |
| curl / DuckDB | 60,141 | 58,435 |
| Go sources / PyArrow | 56,917 | 59,969 |
| Go sources / DuckDB | 57,751 | 59,967 |

This is roughly 7–9% of total allocations, more than the 16KiB logical terminal array census because append grows it in stages. No material allocation change in 64KiB or wide fixed, Zstd, dictionary and DELTA controls. Individual unpinned time outliers remain (one Arrow arm around 1.95× paired stock; other mirror .84×). Keep the narrow admission rule; transfer onto the selected field-layout code without rebuilding the discarded full layout, verify acceptance and errors, and repeat under pinned CPU controls before selection. No CPU improvement, signed throughput or whole-read benefit claim.

[Summary](summary.tsv), [raw receipts](receipts.log.gz.b64). Verify with corrected runner and existing native fixtures; the patch and tests are in [plan](PLAN.md).
