# MA480: group cold Parquet page metadata allocations

**Candidate, not selected.** Keep the existing header parser and its verification, but let wide recipes allocate metadata in groups of up to 32 pages, lazily, as valid page slots are encountered. Distinct page objects still have stable addresses. Lightly populated or narrow recipes do not reserve slabs; no persistent representation or cache policy changes.

Uncached in-memory native 4 KiB range medians, baseline/candidate/candidate/baseline:

| Columns | Allocations/op | Allocated B/op | Median baseline/candidate |
|---|---:|---:|---:|
| 16 | 243 → 243 | 37,920 → 37,920 | 38.0/35.9 µs |
| 128 | 608 → 484 | 109,936 → 108,912 | 99.5/89.1 µs |
| 1,024 | 3,270 → 2,278 | 678,576 → 670,384 | 480/459 µs |

This avoids almost a thousand heap allocations per tested 1,024-column short range, while byte volume falls only 1.2%. Do not characterize the timer as engine-wide speed. Exact seven focused tests pass, including the existing Parquet producer, store ranges and dictionary controls, with regenerated DF50 identity. Forward qualification above MA479, including physical stored ABBA, race, vet and standalone, remains open.
