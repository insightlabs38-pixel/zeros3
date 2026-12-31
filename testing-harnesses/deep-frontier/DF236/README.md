# DF236: record collections, ordered keys and values with generations (section 16zz4, `zeros3 records`)

Contributor slot 1 of DF236-DF239; DF239 integrates and runs the gates. Pin research/next b811b52a (DF232-DF235 integrated). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, one disk; every timed arm in one process, same host, interleaved per generation; rec2 is the A/A.
Read: 16za/16zm node maps, 16z volumes, DF225 state runs, DF212-215 tables; SQLite file format, LMDB paper (COW B+tree), RocksDB overview
(LSM runs), Iceberg spec (snapshot metadata). Nothing of theirs is ported.

## Gap and choice
Ordered keys existed only as private maps (file trees, catalogs). A consumer with records put an object per key (no atomic batch beyond
DF188, no read at an old generation, no diff) or rewrote a file per generation. Compared: (a) record collections over the shared content-defined
map; (b) SQLite page images as volume generations (no consistent-snapshot API without cgo); (c) LSM runs ingested as SSTs (DF225 has runs;
runs keep what they replace reachable). Taken: (a).

## What was built
- **Roots** `records/<uuid>/<gen>.zrc` (`ZS3RECRT`, CRC32C), nodes `ZRN1` of the file-tree map kind without overlay runs: cuts follow keys and
  row sizes, so `contents` (top node digest) is a function of the records alone, in any store. Values inline up to 1 KiB, else CDC chunks
  with SHA-256 (shared with objects of the same bytes). Feature `records` fences older builds.
- **Batches**: puts, deletes, checks (absent, present, value SHA-256), expected head; all of one generation or nothing; bounded ops/bytes.
- **Reads** at any retained generation: get, scan (range, prefix, both directions, after, limit), diff by shared subtrees (also across forks).
- **Lifetime**: fork without copying, retain, delete; reachability, live graph, verify, gc, usage, handoff, DF201 protection/mend count them.
- **Export/import**: one self-checking file, each node and chunk once, incremental from a base, `-as-new`. HTTP `/_zeros3/v1/records/`, CLI.
- **Independent reader**: `code/zrx_read.py` (Python stdlib) decodes an export from bytes alone; equal to the store's scans on every
  generation (raw/external_reader.txt), refuses a flipped byte.

## Results (raw/lab.txt; disk-last = keep 1 generation, three online passes, closed)
| | rec | obj per key | file per gen | file tree |
|---|---|---|---|---|
| repo (60 commits, 97.8 MB put): disk / settled MB | 98.3 / 42.5 | 103.0 / 44.9 | 106.5 / 42.4 | 98.3 / 42.4 |
| repo, sparse generation: grew median, time median | 9.3 KB, 1.8 ms | 16.1 KB, 16 ms | 145 KB, 258 ms | 9.0 KB, 1.5 ms |
| orders (50k rows, 28 gens): disk / settled MB | 29.8 / **1.98** | 89.4 / 39.7 | 64.6 / 7.44 | 32.0 / 2.05 |
| orders: load; sparse gen grew median, time median | 118 ms; 173 KB, 5.2 ms | 11.6 s; 119 KB, 123 ms | 97 ms; 1.79 MB, 78 ms | 575 ms; **8.6 KB, 2.8 ms** |
| orders: point get; scan of 1000 with values | **3 us; 0.4 ms** | 11-132 us; 10-121 ms | - | 24 us; 70 ms |

Node size: 4 KiB target settles smallest (2 KiB 2.42 MB, 16 KiB 2.93 MB). Export of the whole repo history 98.1 MB in 0.39 s, import 0.39 s;
the last 10 generations 181 KB. Diff of adjacent generations reads 6 nodes (0.16 ms); orders load vs head: 45319 changes, 3418 nodes, 69 ms.
obj times vary between runs (three runs: get 11-132 us); rec A/A within 10-40% on the small medians, equal on bytes.

## Negatives and limits
- **Sparse small values**: a batch of 20 scattered puts rewrites ~20 leaves and their parents, 173 KB, where a file tree's overlay runs
  write 8.6 KB and fold later (both 21 MB over the history, equal settled). The price of a commitment of contents alone; COW as LMDB.
- The earlier settled-bytes negative (30 MB) was the lab: records in the active segment are reclaimed only after the next pass seals it
  as quiet (DF72) and a third repacks it; with three passes rec settles to 1.98 MB. Not records-specific.
- Remote-backed stores: reads work after offload (TestDF236RecordsRemote); recalled chunks are not cached, so each generation read
  fetches again (40 MB fetched for 20 MB offloaded in that test), as for other roots.
- Not integrated (DF239 seam): owner-scoped endpoints, captures, archives (15n), transactions over several roots (16zx).
- Defect found here and fixed: the CLI panicked at start (`-to` defined twice); flags now go anywhere, `create`/`import` begin a store.

## Proof
10 tests + fuzz (raw/targeted_final.txt, final source 256abd48, normal 13 s and retire-all 20 s): independent per-generation model with
both scan directions and point reads, conditions and conflicts, offline gc across a reopen and damage reports, export/increment/as-new, HTTP,
maintenance racing batches, forks and readers, crash cuts, DF201 mend, remote offload, CLI. Existing paths touched (raw/targeted_normal.txt, 18 s): DF49 graph/usage, DF150
graph of trees, DF182 tiers, DF200 generation tiers, DF201 every file/roots gone, DF140 fence. Race on Online/Model/Server (raw/race.txt),
fuzz 60 s 178k execs (raw/fuzz.txt); both on source 432a1930, which differs only in the CLI. Not run: the authority revert test (its fixture
has no records; the change adds `records` to its keep list). Costs per test: raw/test_costs.txt. Lab: code/lab.sh.

## For DF239
Taken: section 16zz4 (RecordsRoot, recMap, recGeo, recordKind, Records* API, recordsOp/handleRecords, runRecords); hooks in captureVolumes,
volParse, eachNode/newMapAhead, volRootRefsAt, rootCounts, usage typedRoots/usageDirectory, handoffKnown, protection classes and mend,
unknownFeature, authLowerFloor keep list, repairLevels; discovery `records: 1`. Docs: OPERATIONS "Record collections", STATUS rows.
