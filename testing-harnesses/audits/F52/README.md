# F52: scientific and columnar storage-native projections

Pin research/next d1a28c22c (engine ca04c184, DF164-DF167 integrated, fast and authority gates pass on 5eca37281).
Candidate: patches/0001 (engine and focused tests; `git am` on d1a28c22c gives engine blob 786fb6b4), local branch f52-cand
7353e4567, its binary built 10:52Z and recorded in d39192b60 before any held-out byte (11:03:58Z) (FROZEN.md, written earlier, names the held-out sets). Run in parallel with F51 by the user's leave. Labels: measured
(this host, 4 vCPU), dev/held-out, generated (authentic values rewritten by a named writer).

## Verdict
1. **The remaining gap is not reading; it is storing what readers consume.** pyarrow and DuckDB send the same range GETs
   to ZeroS3 as to any store; on loopback the server spends 10-60% of a query's client wall in CPU (SHA-256 checks and
   decoding of the chunks a range touches), and the candidate stays inside the A/A spread (dev 0.89-1.04x, held-out 0.75-1.15x, A/A 0.86-1.10x). Request count is the client's (2 HEAD + 2 footer GETs
   per file before data with pyarrow); nothing native changes it for independent readers.
2. **Exact column projections work today, but cost.** `code/pqproject.py` makes a valid Parquet file of chosen columns
   with the server's `compose`: column chunks (pages, dictionaries, indexes) are byte ranges of the source, only the footer
   is new, the source is pinned by ETag, the server checks size and SHA-256. 63 dev and 134 held-out projections read
   equal to the source columns through pyarrow (types included) and DuckDB. On the pin each moved column chunk loses about a
   CDC chunk at each edge: 35.4 MB new for 181.5 MB of dev projections, 72.1 MB on held-out.
3. **Patch 0001 (adopt as the next DF scope): cut Parquet streams at column-chunk boundaries.** The chunker follows the
   page chain from "PAR1" (Thrift PageHeaders, inline ColumnMetaData, the footer) and cuts at dictionary pages, around
   inline metadata, at the chain end and at data pages 64 KiB past the last cut. No format, feature or flag; every ingest
   route (PUT, pipelined PUT, multipart completion, compose, sync scan) cuts alike; older builds read the result.
   Projections then cost 0.77 MB (dev, 46x less) and 11.8 MB (held-out, 6.1x); same-writer rewrites store 3.5-32x fewer
   new bytes; small-column reads verify 2.9-6.5x fewer bytes. Costs: +15-36% chunks; multipart completion +30-40% CPU and
   dead part chunks until repack (below).
4. **Arrays: a reference catalog beats a native projection.** For an HDF5 file a kerchunk catalog (27 KB object) lets
   zarr read exactly the chunks needed (17.7 MB in 64 GETs, 1.9 MB in 8) where h5py over s3fs pulls 52 and 136 MB; a Zarr
   projection by compose reads the same but stores 62.5 MB more (44%) on both builds. Aligned cuts for HDF5 need its chunk
   index (IDEAS 1). Patch 0001 leaves non-Parquet bytes chunked exactly as before (measured: identical chunk lists).

## Results (measured; raw/)
| | pin | candidate |
|---|---|---|
| dev projections, 63 (57 one-column, 3 three-column, 3 all) of 3 TLC files, new unique bytes | 35,374,330 | 774,590 |
| held-out projections, 134 of 6 files, new unique bytes | 72,139,267 | 11,839,111 |
| held-out per source: TLC yellow 2025 / green / pyarrow page index / DuckDB (new as % of projection) | 8.2-9.6 / 60-66 / 6.8 / 19.0 | 0.14-0.57 / 0.7 / 0.42 / 5.7 |
| source chunks: dev TLC / held-out | 2,694 / 3,728 | 3,093 (+15%) / 4,625 (+24%) |

Rewrites by one writer, new unique bytes after v1 (raw/e2; v6/v2 are dominated by genuinely new rows/columns):
| writer | drop 2 cols | reverse col order | reverse row groups | drop a row group | add a column | append rows |
|---|---|---|---|---|---|---|
| dev pyarrow 27 | 951,976 / 64,258 | 5,570,250 / 228,928 | 364,162 / 11,384 | 109,503 / 9,012 | 5.87 / 5.51 MB | 62.80 / 62.53 MB |
| held-out pyarrow 27, page index | 1,258,175 / 275,182 | 9,031,415 / 641,915 | 982,917 / 157,689 | 159,802 / 135,153 | 6.08 / 5.72 MB | 62.86 / 62.66 MB |
| held-out DuckDB 2.0.1 | 6,540,969 / 923,656 | 30.26 / 8.73 MB | 29.19 / 28.85 MB* | 32.25 / 32.67 MB* | 11.11 / 8.15 MB | 73.20 / 73.17 MB |

pin / candidate. *DuckDB rewrites re-partition rows (122,880-row groups), so pages are new in both; the candidate is 1.3%
worse on one. Chunks after the series: +17% (pyarrow), +27% (DuckDB).

Reads (raw/e3; 9 interleaved rounds, round 0 dropped; per-thread ns CPU): server CPU cand/pin per query 0.82-1.04 except a
startup-affected first query (meta, 1.71 dev, 0.95 held-out) and nobuf flag held-out 1.15 (+2.3 ms). All 810 query runs (3 series
of 270) returned one result digest per query across arms and readers. Decoded-and-verified bytes per query from the chunk lists and the
recorded ranges (code/e3_verified.py): dev flag 1.70 to 0.59 MB, fare -7%, unbuffered full scan -10%; held-out flag 5.33 to
0.82 MB, fare -20%, full -23%; footer reads touch 6 to 19 chunks for the same bytes.

Ingest (raw/e2): single PUT CPU equal (0.24-0.33 s per ~60 MB both). Multipart, 5 MiB parts: completion re-chunks the
whole object (as the pin does) but may adopt part chunks only after the page walk ends, so server CPU rises 0.41-0.49 to
0.55-0.65 s, and before maintenance the store holds 212.5 MB for 126.8 MB live (pin 143.0 for 134.1); `repack -apply`
leaves 127.7 MB (pin 138.5). Unique bytes equal those of single PUTs in both builds.

Compatibility (raw/compat): the pin opens a candidate store and the candidate a pin store; verify -deep OK both ways and
on a multipart store; 66 of 66 objects read across. Tests: TestF52PageCuts{Agree,Projection,Off,Bounded} (all ingest
routes against a reference cutter; projection shares every page chunk; non-Parquet and nopagecut equal plain CDC;
crafted files bounded by the cut budget; damaged/truncated fixtures exact), FuzzF52PageCuts 60 s, race on the F52 tests,
and 169 neighbouring ingest/multipart/compose/DF113 tests (normal mode; STATE). No final DF gate was run (audit rule).

## How the candidate decides cuts
Positions come from the page chain only; a cut needs 1 KiB before a dictionary page, inline metadata or the chain end,
64 KiB before a data page, nothing before the first page and the page after metadata; at most 8 + offset/16 KiB format cuts.
Decisions read at most 64 KiB past a position and do not depend on how bytes arrive. Threshold sweep on dev (raw/e1/seg-*):
16 KiB brings DuckDB projections from 9.7% to 6.2% new but doubles pyarrow-27 chunks; 1 KiB is 4x chunks.
Limitation: a data page that opens a non-dictionary column chunk is a cut only past 64 KiB, so DuckDB files gain least.

## Path to production
1. DF scope: land 0001 with the fast and authority gates; keep `nopagecut` as the ablation. Expect one-time loss of
   sharing between Parquet objects stored before and after (cuts differ; reads unaffected). Sync peers of mixed builds
   stay exact and share less.
2. Multipart: carry the walk across parts uploaded in order (record the next position at part commit) so completion can
   adopt; until then document the completion CPU and run online maintenance `all`.
3. Ship projections as a client workflow (`pqproject.py` or a `zeros3 compose -parquet-columns` front end): no server
   format; projections are ordinary objects with their own identity, sources named in the compose reply.

## Compared, rejected or not pursued
- Every page start a cut (first prototype): 4x chunks on pyarrow-27 files (3.7 KB pages) for no projection gain (measured).
- Server-side selection or multi-range GET: no independent reader here sends them (pyarrow, DuckDB, h5py, zarr).
- Dot's Parquet terminal-frame work (LR1012-MA4258, read-only) prices footer suffix frames in the representation layer,
  50-65 KB per cold footer read; orthogonal to column-chunk cuts, not duplicated. DF113 owns Parquet representations
  (deltas stay the default there); DF162 owns checkpoint groups.
- A `_metadata` catalog maintained by the engine: clients already write it; not built or measured.
- Re-encoding columns, SQL, or code execution in the engine: out of scope by design.

## Thin spots
Loopback only: no shaped RTT (requests are identical across arms, so latency would scale equally). One host, page cache
warm after round 0. DuckDB reads through fsspec, not its httpfs (extension download blocked). Generated rewrites stand in
for lake rewrites. The array family is one HDF5 file written by h5py from authentic ERA5 values.

## Files
FROZEN.md, STATE.md, IDEAS.md; patches/0001 (`git am` on d1a28c22c); code/ (pqproject.py, e1-e5 drivers and summaries,
gen_rewrites.py, gen_h5.py, pq_pages.py walker oracle, zs.py, proxy/ counting proxy, lab/ engine-chunker lab as .txt);
raw/ (inputs.txt, e1-e5 JSON/JSONL, proxy traces, chunk-end dumps, compat, tests).
