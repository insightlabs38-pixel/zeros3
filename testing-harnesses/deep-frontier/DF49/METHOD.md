# DF49 method

- Phase A/B lab (`code/zeros3_df49lab_test.go.txt`, build tag `df49lab`, copied into the root as `.go` to build):
  one store per population, objects of one size (1 KiB lands in segments/packs; `ZEROS3_DF49_LOOSE=1` writes
  loose files), passes through `maintainOnline` with `reuse` (scheduled) after 0 / 0.1 / 1 / 10 / 100% overwrites
  and a 1% delete, `ZEROS3_DF49_EXPLICIT=1` adds an explicit pass and the scheduled pass after it, process CPU
  (getrusage user+sys), allocation (TotalAlloc), live heap after the pass, the report's graph fields.
  `ZEROS3_DF49_GRAPH=0` runs the same binary with the live graph off (the DF48 memo arm); `ZEROS3_DF49_PROF`
  (`PROFALL=1`: every pass) writes CPU profiles; `ZEROS3_DF49_VERIFY=1` compares every incremental pack usage
  with the full walk.
- Correctness (`zeros3_df49_test.go`): an independent oracle (namespace, history and snapshot roots enumerated
  from scratch, every manifest read) gives exact root, chunk and UUID multiplicities; after every step of a
  mutation sequence (overwrite, double overwrite, snapshot, delete, revive, prune, multipart part/complete/abort,
  duplicate content, loose writes, restore, consolidation, maintenance, snapshot drop, reopen) and at every
  rotation slice, the graph's counts and the mark's live set must equal it, and every incremental pack usage must
  equal the full walk. Concurrency: four writers during 30 passes, final oracle and deep verify. Damage within a
  rotation, loose chunk removal, transient roots, broken premises (log overflow, lost capture) are separate tests.
- Mutants (`code/mutants.py`): each mutation of the graph or usage logic must fail a DF49 test.
- Confirmation h49 (FROZEN.md, committed before any h49 run): the real runner's scheduled and kick passes over a
  14-epoch chronological trace with snapshot publish/delete, multipart, restart and bulk rewrite, three fresh
  synthetic families, three reps with alternating arm order, incumbent = DF48 close lab binary (tag `df49base`),
  full scan after every pass, candidate graph == oracle after every pass, reads, reopen, verify -deep. Rules
  evaluated by `code/h49_rules.py` unchanged.
- Noise: dev passes vary +-15-25% at 200k run to run; h49 sums over epochs and takes medians of 3 reps.
