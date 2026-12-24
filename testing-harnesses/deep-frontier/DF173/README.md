# DF173: table records, rows of mixed fields as bytes or as text

Baseline research/next 11517b73 (engine 2a7608a9). Contributor slot 2; DF175 integrates and qualifies. MB = 10^6 bytes, CPU = seconds of the process.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. **Outcome: pack codec 15 (feature `packtable`), on by default, chosen per record by length. No schema, format parser or flag.**

## Where mixed records cost bytes
- DF139 codes one number width per record; DF135 and DEFLATE see a table as bytes. The audit F54 closed the binary half: rows of one length, cut into fields. Its text
  prototype (columns, untyped) saved 5-8% of CSV stores and was not recommended.
- CSV, logs and JSON lines had the larger gap. The same numbers, typed, take a third to two thirds of a static block's bytes.

## What was built (zeros3.go, section 4b6)
1. **Rows of one length**: F54's patches 0001 and 0002, ported; the plan cache became a cache of finished records (8 MiB), so the length a planner sees is the one stored.
2. **Lines of text**: a delimiter, leading words or a template cut lines into fields; dates and identifiers split into their numbers. A column is scaled integers (fixed or
   trimmed decimals, zeros or spaces in front), codes of few strings, or strings, these again as templates with typed holes. The encoder prints each cell it reads and keeps
   what differs (`007`, `-0`, `1e5`) as text; lines of another shape stay as they are.
3. **Context inside a record**: a column may be taken less an earlier one, or as in the last row with the same key; all strings share one block.
4. **Choice**: columns that look dearer than 3/4 of DEFLATE are given up before coding; lines must save a sixteenth over a static block; a table at 5/8 of DEFLATE skips the static
   coder, which is why maintenance often gets cheaper. Constructed references (DF132) are now weighed against tables, not only against DEFLATE.
5. `repack -recompress` also codes packs of older builds again if a sample shrinks by `-raw-min-benefit`: a CSV store of the pin went from 5.3 to 3.1 MB of packs in 3.3 s.

## Results: stores over S3, online maintenance, every object read back, `verify -deep` clean (raw/stores.txt)
Three held-out sets, each listed and committed before its fetch (code/HOLDOUT.md); two interleaved runs per arm, pin to new.

| set | packs MB | whole store | maintenance CPU | first whole reads, CPU | 4 KiB p50 / p95 | 1 MiB p95 |
|---|---|---|---|---|---|---|
| 1 CSV, 9 files | 3.19 to 2.48 (**-22%**) | -17% | 8.0 to 8.6 | 1.6 x | 1.04 / 1.44 x | 1.6 x |
| 2 CSV, 6 files | 3.16 to 2.29 (**-27%**) | -22% | 5.7 to 6.1 | 1.4 x | 0.97 / 1.24 x | 1.5 x |
| 1 logs, 6 | 2.12 to 1.28 (**-39%**) | -29% | 7.0 to 5.1 | 1.2 x | 1.21 / 1.38 x | 1.3 x |
| 2 logs, 2 (stack traces, Android) | 0.68 to 0.66 (-2%) | -1% | 2.0 to 2.8 | 1.4 x | 1.08 / 1.03 x | 1.0 x |
| 3 logs, 8 | 1.32 to 0.68 (**-48%**) | -29% | 7.0 to 4.1 | 1.2 x | 0.94 / 1.21 x | 1.3 x |
| 1 JSON lines, 2 | 0.61 to 0.47 (-23%) | -16% | 2.7 to 2.6 | 1.2 x | 1.11 / 1.25 x | 1.1 x |
| 1 and 2 LAS, FITS, miniSEED, 7 | 2.53 to 2.35 (-7%) | -5% | 2.3 to 3.3 | level | level | level |
| 1 four edited versions of two CSVs | 0.93 to 0.82 (-12%) | -6% | 4.6 to 5.4 | level | 0.87 / 0.86 x | 0.9 x |
| 1 and 2 controls, 11 | 23.0 to 23.0 | 0 | 8.3 to 8.8 | level | level | level |

- Peak RSS 0.89-1.17 of the pin's. Only the first freeze met set 1 unseen: its packs were the same within 1% (logs -36%), but CSV took 16% and the
  versions 47% more CPU, because tables were coded in full before they lost. The estimate in (4) came from that; it changed 5 of 781 records (+0.5% of CSV).
- Set 2's logs already share more between records through references than a table saves in one. The price in (4) made development logs 7% smaller; set 3 is the same with and without it.
- **Missed:** 25% expected for set 1 CSV and set 2 logs, 10% for binary, and at most 1.05 of the pin's CPU for set 2 (1.06 CSV, 1.39 logs). The binary rows add 40% CPU.

**Records** (raw/records.txt, raw/controls.txt): 19 of the 25 CSV, log and JSON files of sets 1 and 2 shrink by 17-69%. A table read by chunk is smaller than `xz -9e` of the *whole file* on 11 of the 15 CSV
and tab files and than Parquet (zstd 19) of its columns on 12 of 14. Decoding runs at 120-370 MB/s, two to four fifths of a static block's rate.
**Layout oracle:** on three LAS files the row length is the declared one. On two every declared boundary is a cut and some 16- and 64-bit fields are cut further; on the third one boundary is crossed.

## Tried and not kept
- Context across records: strings of the first record of a table given to the next save logs 12-24% and CSV 0-8% of already small records, 1.1% of the logs' logical bytes, for a
  dependency between records in every reader, repair and tier move. Records of 256 KB instead of 64 take 7-37% less: the ceiling, tables and numbers included.
- Predicting binary columns from one another (0-4%); a string block per column (worse); the value after the last occurrence (nothing); long doubles as strings (3% on the one file).

## Limits
- One host. Doubles printed to 17 digits (`energy.csv`, `quakes.csv`), nested JSON and lines of many shapes stay static. JSON with optional keys gains where 3 of 4 lines have the same cells.
- Online maintenance never codes an old pack again on its own. Older builds refuse a store with table records (checked with the pin), as with every codec before.

## Tests and hand-off
zeros3_df173_test.go: 9 tests, 3 fuzz targets (raw/tests.txt). No existing test or fixture was changed. For DF175: codec 15, feature `packtable`, report field `table_selected_packs`; it is in
the same feature lists as `packnum`. Producer sums and the source map are current for this engine alone.
`code/panel_test.go.txt` (tag df173lab), `code/controls.py`, `code/tab.py`; stores by F54's `code/s3panel`. Read: F54, Pcodec, OpenZL (columns by kind), CLP and Logzip (templates).
