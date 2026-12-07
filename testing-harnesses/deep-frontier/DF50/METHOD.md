# DF50 method

## Separation
- Screening and design (dev): `code/lab.sh` (`raw/phaseB/dev1.json`, families cdc-4k, cdc-whole, xd-4k, xd-64k;
  seeds 4300-4405, 80000-90049), the D45-I5 reproduction `code/stale_table.sh` (`raw/phaseA/stale-*`, corpus
  seed 5100) and the producer retrospective `code/zeros3_df50retro_test.go.txt` over the 26 DF close commits
  (`raw/phaseA/retro-decls.tsv.gz`, `areas.txt`, `plumbing.txt`).
- Frozen confirmation h50 (FROZEN.md, committed e75e0892 before any h50 run): fresh seeds 93000+, signed HTTP.
  Attempt 1 was a harness path defect (LEDGER); rules unchanged.

## Arms
Candidate: the DF50 engine. Control: the same binary with `servingPurgeWholesale` (purge points call
`purgeReadCaches`, the DF49 code path, unchanged). Two stores per family built identically in one process;
arm order alternates each cycle; client and server share the process, so read CPU includes both HTTP sides
equally. The in-process control avoids cross-binary noise; it differs from the DF49 binary only in the tags
and fences that the wholesale path never consults.

## Oracles
- Exactness: every signed GET compared with the bytes written (status 200/206 exact).
- Retention: after each rep, every cached chunk and manifest must be in a fresh `computeReachability` live set
  (authority body pieces included) in both arms; `Verify(true)` clean.
- Unit/mutation: `TestDF50*` (prune precise vs wholesale, shared content, restore digest, fences, programs,
  concurrency under -race, source digest, guard fallback); 13 mutants (`code/mutants.py`), all killed.
- Plans: R7 compares each variant's planning report (planned bytes and ordered change list) with its own
  cache-off run.

## Noise
4 vCPU host, GOMAXPROCS=4, nothing else heavy during h50 (docs only). Ratios sum CPU over 3 reps x 14 cycles;
p99 pools 2800 requests per arm and family; H3 has an absolute bound for its tiny cells.
