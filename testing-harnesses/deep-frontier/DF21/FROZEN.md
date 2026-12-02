# DF21 frozen held-out confirmation (layout and compaction)

Frozen before any held-out lane ran. Set: DF20 `holdout` (caniuse-db JSON,
GNU sed tars; SHA-256 pinned in DF20/fixtures.tsv), stagger 4, keep 2.
Engine: the revision that commits this file plus the candidate default
change, one test binary for every arm. Arms run in pairs on disjoint CPU
pairs (GOMAXPROCS 2, `taskset`), baseline and candidate of one policy side
by side so both see the same I/O contention.

Arms (placement after each optimization):

- **B** `full`: the pre-DF21 default (every partly dead or raw-holding pack rewritten).
- **I** `incremental`, consolidation off: DF20's benefit rule alone (MinBenefit 0.25).
- **C** `incremental`, consolidation on: the candidate default (MinBenefit
  0.25 plus small-pack consolidation, < 1 MiB, 4 per tier).

Lanes: eager × {B, I, C}; scoped × {B, I, C}; settle with
`ZEROS3_DF20_MAXDELAY=3` × {C}; deferred × {C}.

Rules (ratios of lifecycle totals; "files per whole read" is the mean number
of distinct store files a traced whole-object GET touches):

1. Writes: C/B physical lifecycle writes ≤ 0.90 on eager and on scoped.
2. Allocation: C/B final allocation ≤ 0.90 on eager and on scoped.
3. CPU: C/B background CPU ≤ 1.10 on eager and on scoped.
4. Read objects: C/B files per whole read ≤ 1.30, and C/I ≤ 1.00, on eager and on scoped.
5. Consolidation cost: C/I writes ≤ 1.05 and final allocation ≤ 1.05 on eager and on scoped.
6. Bounded delay: settle-D3 (C) mean allocation while histories arrive
   ≤ 0.85 × deferred (C), and its background CPU ≤ 0.50 × eager (C).
7. Exactness: every lane PASS (deep verify, every retained version reads back acknowledged bytes).

A failed rule is reported as failed; thresholds are not revised after the run.
