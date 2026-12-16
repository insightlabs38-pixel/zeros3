# DF117: physical tier policy and reconstruction-ordered layout

Baseline research/next 36c8ab25 (DF115_DF116_INTEGRATED), shared with DF118. Host: 4 vCPU, 15 GiB, ext4, go1.27.0.
Lab: F40's physical-lifecycle lab (code/df117lab_test.go.txt) on authentic held-out histories (psf/requests,
pallets/flask, owid co2, expressjs/express with weekly authority migration) plus F40's generated zipf family;
generated workloads are labelled as such. Single runs are sequential; A/B are interleaved ABBA.

## Adopted

1. **Shared authority closures (defect).** The full-scan observer folded a root's tier into an authority record's
   closure only for the first root that visited it, so a delta base reached first by a colder root kept the colder
   tier: a hot current object's base was placed cold. The scan now refolds visited closures (TestDF117SharedAuthorityBaseTier, fails on the baseline).
2. **Exact tier projection in the live graph (A).** Each DF49 count keeps its hot and warm shares; every owner
   (manifest, authority record, representation root) is counted at its effective tier, so a changed root moves only
   its owner's share and an owner whose tier changes moves its closure (manifest re-read; record/rep edges kept, record
   tiers propagate deepest-first). Transient roots (after T0, multipart) are a per-pass overlay. A different policy
   file, or any share out of range, rebuilds by the full scan with the observer; explicit passes audit the projection
   against it. Placement passes now mark by delta; before, every one dropped the graph (F40: mark 3.0 -> 10.8 s).
3. **Incremental pack classes (A).** Only packs holding a chunk whose liveness, tier or locator entry changed (graph
   flipP, new levels, transient overlay) are reclassified; any retirement classifies all. Every incremental class
   is compared with a fresh one in tests and in full-length lab runs.
4. **Quiet seal in placement passes (C, defect).** Placement passes ran DF37's rotation instead of DF85's quiet seal,
   so a placement store's active segment kept history and dead bytes until it rolled (express: 8.8 MB segment, 2x the
   local footprint, and most history never placed). A placement pass that does not rotate now applies DF85's rule.
5. **Online misplaced share 25% (C).** Placement rewrites a mixed sealed pack only when a quarter of its live bytes is
   misplaced (DF37's quarter rule; the offline `tier rebalance -min-misplaced-percent`, which stays exact by default).

## Evidence

- Exactness: TestDF117GraphTiersMatchOracle (35 delta marks plus audits over fan-in bases, chains, replacement,
  retirement, reps, snapshots, multipart, deletes, prune, transient roots, policy change, reopen) equals a slow
  independent oracle; full-length lab runs with a full-scan audit after every pass and class verification: 0
  mismatches on requests, flask, zipf, express+migration (raw/audit-full-length.txt, ~5,200 incremental passes).
- Held-out ABBA, placement passes, new/base (raw/ab-placement.tsv; A/A spread in brackets): pass CPU express+migration
  0.57x [0.3-2.2%], requests 0.80x [1.6-5.8%], flask 0.81x, zipf 0.92x; co2 1.05x within base A/A 10% (compression
  bound). Mark 0.24-0.39x, classification 0.05-0.65x, allocation 0.66-0.92x. Byte-hours and writes equal on zipf, co2,
  express; requests/flask differ by up to 4% in packs placed from lab timing (base itself varies; an audited new-engine
  run slowed to base speed matches base 398/400 passes).
- Scaling (GENERATED, raw/scale-generated.tsv): mark per pass 24/26/48/158/396 ms -> 9/7/12/45/86 ms at 10k-100k
  roots, 20 overwrites per pass. Classification stays O(touched packs x their records): random churn over a dense
  store touches most 64 MiB packs (82 ms vs 79 ms at 100k roots, 1.6% of pass CPU); per-record class counts would
  remove it but were not worth their state at that share. Resident: +2.6 MB on an 18.4 MB graph at 100k roots;
  the rebuild pass after reopen costs 10-25% more CPU than the baseline's full scan.
- Migration policy (raw/migration-arms.tsv, requests): baseline placement 2482 GB-h, 137 MB writes; quiet seal exact
  835 GB-h, 508 MB; quiet + 25% 855 GB-h, 181 MB; 50% 860, 170 (twice the misplaced debt, 42 vs 22 GB-h); no
  placement 878, 168. Express and flask agree. Pass CPU is 5-9x the baseline placement: ~75% is encoding placed
  history with the cold codec (lzrc/native dictionaries), work the baseline skipped by never sealing.

## Measured negatives and limits

- Reconstruction locality (B, raw/locality-arms.tsv): placement leaves current reads unchanged, but cold historical
  reads are 2.5-2.8x slower at p50 (requests 244 -> 612 us, co2 42 -> 117 ms) while device bytes fall (co2 -30%) and
  fan-in barely moves (1.28 -> 1.38 packs per version). The limiter is cold-codec decode CPU, not pack opens or order.
  B5's reconstruction-ordered layout (the different candidate) does not move it at matched writes: express+migration
  doubles writes and takes 4.4x pass CPU for -22% p50 and no p90 gain; no effect without authority families.
- Git histories are single-chunk objects (files per object <= 1); co2 is the only multi-chunk family here.
- Record pieces written as loose files (the authority lane's retire-all mode) stay loose, so online placement does
  not move them to warm/cold; DF117 did not change loose handling (tests asserting physical tiers are CDC-specific).
- Local allocation only; remote prices, offload and collection are DF118's (see Interfaces). One host.

## Interfaces (DF118)

No persistent format change. maintSelectPlacement takes classes from placeCache and MinMisplacedPercent;
remoteCompactions is unchanged here. maintainOnline runs maintRotate then, without a rotation, maintRotateQuiet.
New report fields: placement.classified_packs, below_misplaced_share(_logical_bytes); MaintOptions.MinMisplacedPercent.

## Reproduce

code/fetch40.py (data), code/build.sh TREE OUT [base], then code/queue.sh (A/B), code/scale.sh, code/cqueue.sh,
code/bqueue.sh with DF117_WORK set; score with ab.py, scale.py, cscore.py, bscore.py. Tests: `go test -run TestDF117 .`
