# DF172: views of scientific datasets that cost only their metadata

Baseline research/next 11517b73 (DF168-DF171, engine 2a7608a9). Contributor; DF175 integrates. MB = 10^6 bytes, CPU = seconds of the server process.
Host: 4 vCPU, 15 GiB, loopback, page cache warm. Read: F52 (complete, its patch 0001 is the start of this work), DF110, 112, 113, 116, 162, 163, 171. Atlas and
F45 are in no branch that was read.

## What was wrong
- Readers (pyarrow, DuckDB) already get what they need by range GETs; F52 found nothing to win there. What costs is **storing what readers consume**: a file of some
  columns, a rewrite with a column more, a Zarr store out of an HDF5 file. Bytes that move lose about a chunk at each end.
- F52's cure (cut chunks where Parquet pages start) stored up to 36% more chunks, left DuckDB files mostly as they were, cost 32% more CPU on multipart uploads and left the parts' own chunks
  as garbage: 210 instead of 140 MB on disk before maintenance.
- F52's projection script copies offset indexes as they are. They hold file positions: DataFusion, which uses them, cannot read the result.

## What was built (zeros3.go: 3a, seam-aware assembly, 16zd, 16ze)
1. **Cuts at Parquet column chunks, on every way in.** The page chain is followed from "PAR1". A column chunk starts at a dictionary page, at a change of encoding, or
   where the pages hold as many values as the column before. Pages inside a column no longer cut.
2. **Multipart keeps its parts.** A part finds the chain by itself. The background pass that hashes the parts walks the whole file, so a completion knows the cuts without reading the parts again.
3. **`cut_at_ranges` in compose requests** (version 2): chunks end where ranges do, and inside them where the source's own chunks end, whatever cut them.
4. **`zeros3 dataset columns | align | zarr`**: a Parquet file of some columns and row groups, footer and offset indexes written anew; the sources of a kerchunk catalog stored
   again with aligned chunks; a Zarr store of one object per reference. The client reads only metadata; sources are pinned by ETag; views are ordinary objects.
5. Defect on the pin: **`sync` over an existing object of more than 64 MiB always failed**: the bound on answers was applied to the length a HEAD declares.

No stored format or store feature changed. The pin opens and verifies a store of this build and the reverse. Docs: protocol, operations, architecture.

## Held-out results (code/HOLDOUT.md written first, engine frozen; raw/heldout.txt)
| set | what | new bytes, pin to new |
|---|---|---|
| A yellow 2025-01, 59 MB | 22 views, 149 MB | 13.33 MB to **0.06 MB** |
| A green 2025-01, 1.2 MB | 23 views, 3.1 MB | 1.74 to **0.07 MB** (2.2% of the views) |
| B DuckDB rewrites | column added / 2 dropped / reversed / groups reversed / group dropped | 11.1 / 6.5 / 30.3 / 29.2 / 32.3 to 8.0 / **1.0 / 2.8** / 29.1 / 33.0 MB |
| B Polars rewrites | the same | 10.7 / 5.0 / 6.0 / 4.8 / 4.1 to 6.6 / **0.03 / 0.30 / 0.03 / 0.03** MB |
| C GeoParquet, 430 MB | three views, 458 MB | 0.02 MB (new only) |
| D NetCDF4 of an ocean model, 15 MB | Zarr view, 68 objects | 1.54 to **0.008 MB**, after an align that wrote 1.8 MB once |

- Everything asked for in the plan was met. Every view was compared with its source by pyarrow and DuckDB or Polars, with a DataFusion filter through the page index;
  arrays by TensorStore and zarr-python against h5py. All exact, `verify -deep` clean.
- CPU, B: single PUT 0.99 and 1.02 of the pin's, 8 MiB parts 1.03. Peak memory level. On disk after B in parts: 187 to 153 and 108 to 90 MB.
- A view of one column takes 16-20 ms including the start of the command; a 427 MB view 0.7 s, since the server reads and hashes the result.

## Costs and limits
- **Settled size does not change.** After `authority optimize`, gc and repack the pin's deltas win the same space back: 65.98 against 66.07 MB (development rewrites), 61.8 against 61.7 (views, F52's build).
  The gain is what is written, what lies there until then, stores without the optimizer, and views that are read without deltas.
- More chunks: +13% (Polars) to +25% (DuckDB) over the series, +17% for yellow 2025, 18 to 54 in the 1.2 MB file. DuckDB's dropped row group is 2% worse: it partitions the rows anew, no page survives.
- Reads by pyarrow over S3: server CPU 0.82 to 1.11 of the pin's by query (A/A 0.95 to 1.03), wall level. No gain is claimed.
- Files without any dictionary show no sure column starts before one count is known: views of a plain pyarrow file store 10% again (development). Parquet inside a tar is not walked.
- Objects stored before share less with the same file stored again; reads are unaffected.
- `align` rewrites the chunks its cuts split (43-65% of the ERA5 files, 12% of D), history keeps the old ones until pruned, and a multipart ETag becomes the MD5.
- A source whose chunks were retired onto deltas gives a view nothing to take: its bytes are stored again until the optimizer sees them.
- TensorStore reads no Zarr v2 array with a shuffle filter; those views were read by zarr-python only. Catalogs with templates are refused. Files made for writer tests are generated from authentic values.

## Tried and not kept
Cuts at every page 64 KiB on (F52): +17% chunks for the same sharing. A cut only by row counts: missed columns after the first in many layouts. Views cut by their own page walk: they saw other
counts than the source and stored up to 26% again; taking the source's ends needs no guess.

## For the integrator
- Taken: section `16ze`, command `dataset`, compose version 2, ablation `nopagecut`, `testdata/df172`. The title for the source map is in `srcmap.py`; line numbers and producer stamp are not regenerated.
- Changed interfaces: `ingestOptions.part` and `.cuts`, `ingestRequestBody(part int)`, `holdPrefix`/`assembleMultipart` take `*mpState`, `composePlan(…, cut)`. Every user of `newCDCChunker` gets the cuts; code that calls `cdcCut` itself (file trees, appends) does not.
- Fixtures: `TestDF163ComposeRequests` asks for the version after the current one, the test helper `UploadPart` passes its part number, `TestDF78`'s state is a struct. No assertion was weakened.
- Tests: raw/tests.txt, 11 new tests, 6.8 s natively and 19 s with everything retired, two fuzz targets. **`validate.sh` fast and authority were not run**, by assignment.
