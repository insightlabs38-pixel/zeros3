# LR286: parsed recipe savings can carry real request-local heap
On each of 2 CPU IDs, 4 trials at 0/4/12 held prepared views over the same already opened, proven root. Per-copy retained values match across multiplicities and pins. These are incremental GC live measurements, not the sum of transient parse allocations or service RSS.

| Fixture | New parsed live bytes | Potentially prolonged backing | Allocated per parse |
| --- | ---: | ---: | ---: |
| Wide Gisette Snappy dictionary | 2,383,984 | 451,920 | 2,424,944 |
| Narrow Gisette Snappy dictionary | 606,320 | 109,248 | 616,560 |
| Go paths DuckDB | 2,400 | 2,016 | 2,400 |
| Narrow HAR Zstd | 13,936 | 8,944 | 17,056 |

The primary width costs ~2.84 MB if both parsed view and existing borrowed backing would otherwise die. At 32 simultaneous comparable active requests, retaining one each could prolong roughly 91 MB (arithmetic, not a production measurement). Ordinary prepare CPU ~3.0–3.3ms each explains the LR284 crossover. Test a bounded second-use prototype; keep original heap behavior and prove physical reads in single-use and fit controls. [Receipts](RESULT.tsv).
