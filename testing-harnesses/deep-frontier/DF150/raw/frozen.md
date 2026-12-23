# Held-out plan, written before any held-out input was fetched or generated

Development inputs so far: golang.org/x/tools v0.24.0 to v0.29.0, the Go 1.27.5 source tree, synthetic files (seed 7), metadata grids of
100 x 200 files, trees of 10,000 and 100,000 files, SQLite traces with seed 1.

Chosen on them and frozen: inline limit 2 KiB, node target 16 KiB (4 to 64), overlay 128 KiB, fold factor 2, replaced bytes 16 MiB, small
chunks joined, torn chunks written again at a quarter. The engine blob is recorded in raw/holdout.md; a later engine change that
touches section 16za voids these runs.

Held out:
- H1 source tree: Django 5.1, 5.1.1, 5.1.2, 5.1.3, 5.1.4, 5.1.5 (sdists). H2 binaries: numpy 2.1.0 to 2.1.3, cp312 manylinux x86_64 wheels.
  Arms: tree (SyncDir + commit), objects (one object per file by 32 workers, one snapshot per state), host (a directory per state,
  unchanged files hard-linked, sync). The tree arm runs twice per round (A/A).
- H3 one file, 80 MiB: 300 syncs of 8 writes of 8 KiB, uniform and skewed (seed 91); a log of 1000-byte records, 4 per sync, 6 MiB.
  Arms: tree twice, volume, host, tree without the two rules (MERGE=0 TORN=0).
- H4 metadata: 300 directories of 70 files (seed 91). Arms: tree twice, objects, host.
- H5 one-file edits in trees of 2,000, 50,000 and 400,000 files (seed 91).
- H6 SQLite traces, seed 77, 1000 transactions, rollback journal and WAL; every sync is a commit. Arms: tree twice, host.
Three interleaved rounds, order rotated; medians with ranges. Nothing else runs meanwhile.

Expected, and what would refute it:
1. Every state reads back exactly after settling and reopening, and passes Check. (Any difference refutes.)
2. H1, H2: settled bytes tree < objects < host. H1: at most 60% of objects.
3. H1, H2: CPU of later states no more than 1.25 times that of objects.
4. H5: map bytes per one-file commit stay below 4 KB at every size, and p50 at 400,000 files within 2 times that at 2,000.
5. H3 uniform: the tree writes at most 2 times the bytes that the volume writes, and holds at most 1.6 times the file's size.
   The log: at most 15 loose pieces, and at most 6 times the log's bytes written as data. (Not expected to beat the volume or the host.)
6. H4: renaming a directory costs the same whatever is below it; objects pay per key.
7. H6: slower than the host per sync (three barriers against one); how much is the question.

# Second plan, written after the first run and before its own inputs were fetched

The first run (raw/hold1.md, engine 401e77bd) refuted three expectations: later syncs cost 1.86 times the CPU of objects on Django (3), the
commit p50 at 400,000 files was 2.5 times that at 2,000 (4), and a log kept 21 loose pieces (5). Causes and changes: sync opened every
unchanged file; a writer kept every written file listed, 538 MB for 400,000; a piece longer than a write stayed loose once a whole chunk
followed it. One row was void: the lab's objects arm renamed directories with a prefix that matched no key.

Changed since: these three, the lab's prefix, FRESH=1 (one-file edits by a writer that did not build the tree). Parameters are the same.
New inputs: Sphinx 8.0.0, 8.0.1, 8.0.2, 8.1.0, 8.1.1, 8.1.2, 8.1.3 (sdists); SciPy 1.14.0, 1.14.1, 1.15.0 (cp312 manylinux wheels); seed 123 for
everything generated; file 72 MiB, log of 1500-byte records, 3 per sync, 7 MiB; metadata 250 x 90; trees of 3,000, 60,000, 400,000 files.
The seven expectations stay as they were.
