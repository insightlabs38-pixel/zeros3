# DF42 frozen confirmation (written before the h42 holdout was fetched)

## Identities
- Incumbent: `research/next` 0b19341d (DF41 close), `zeros3.go` sha256 `7b464621…`.
- Candidate: the commit that adds this file; its `zeros3.go` sha256 is recorded in LEDGER at push time. Any engine
  change after this commit voids the confirmation (a new labeled development round and a fresh holdout).
- Toolchain Go 1.27.0, linux/amd64, 4 vCPU / 15 GiB host, no other benchmark running; ambient AWS credentials unset.

## Hypothesis
Served reads of XD delta frames and ZW1/ZW2/ZW3 windowed units re-decode the same immutable programs in every
request. A store-wide, bounded (16 MiB), second-sighting-admitted cache of compiled programs, keyed by the record's
content-addressed piece list, removes that work for repeated, overlapping and sequential requests, without cost
on cold or one-shot reads and without changing any other route, format, proof or verification path.

## Holdout (h42; `code/fetch_df42.py`; never fetched or viewed before this file was pushed)
hb-bin (8 PyPI wheels' .so, collection), hb-ver (orjson .so, 4 versions), hz-swc (@swc/core-linux-x64-gnu
.node, ~49 MB, 3 versions: windowed), ht-ts (typescript.js, 4 versions), hv-vue (vue.global.js, 4 versions),
controls hc-npm (3 source packages, small objects) and hc-rnd (4 x 1 MiB random). If a listed version or package is
unavailable, the script skips and logs it; a family with fewer than 2 objects is reported as unavailable, not replaced.

## Procedure
1. Build each family's CDC store once (`df33Build`), lane `opt` = `zeros3 authority optimize -apply` with the
   incumbent CLI (the optimizer is unchanged), kept read-only for both arms.
2. Engine-only cells (`code/zeros3_df42attr_test.go`, DF42_N=300): routes classified per object by its authority
   record (cdc, pin, rep, xd, zw12, zw3, zn7; `hist-` = non-current version); cells r4k/r64k/r1m/whole warm,
   r4k-cold (all serving caches purged per read), hot4k (8 fixed 256 KiB regions), seq64k (consecutive 64 KiB
   requests). Every range is compared with the whole body, which is checked against the manifest SHA-256.
3. Signed panel (`TestDF36Panel`, lanes opt for every family, remote for hb-ver, `verify -deep` per lane).
4. Four repetitions of the engine-only cells and two of the signed panel, order alternated (odd reps inc then
   cand, even reps cand then inc), one process per (store, arm, rep). A cell's ratio is cand/inc of the mean over
   reps. Noise basis (dev, `raw/dev/`): the same arm's whole-read cell varies +-10% between reps; with 2 reps the
   pin-only aggregate of a family reached 1.12 in one run and 0.98-1.04 in three-to-four-rep reruns of the same code.

## Rules
- R1 exactness: zero range/whole mismatches in every harness; `verify -deep` OK on every panel lane.
- R2 principal: warm delta cells (r4k-warm, r64k-warm, hot4k, seq64k of routes xd, hist-xd, zw*, hist-zw*):
  geomean of cell ratios <= 0.60 over all such cells; per family with such routes, geomean <= 0.85.
- R3 large reads on delta routes (r1m-warm, whole-warm): geomean <= 1.00.
- R4 cold delta reads (r4k-cold, delta routes): sum of cand CPU / sum of inc CPU <= 1.05.
- R5 other routes (cdc, pin, rep, zn7, all cells): per family, sum of cand CPU / sum of inc CPU <= 1.07, and over
  all families together <= 1.03.
- R6 memory: program-cache bytes <= its budget in every row; process peak RSS (maxrss row) cand/inc geomean
  <= 1.05 over (family, rep) and worst <= 1.15 (the budget is 16 MiB of pointer-free arrays).
- R7 signed panel: on families with delta routes in lane opt, range4k-warm p50 cand/inc <= 0.85 (geomean over those families);
  per lane, sum of p50 over workloads cand/inc <= 1.05; remote GETs and bytes in cand <= inc.
A rule that fails is reported as failed; no threshold, cohort or cell is changed after the fetch.
