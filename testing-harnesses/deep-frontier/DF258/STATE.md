# DF258 state

- Status: **DF258_READY**. Contributor slot 3 of DF256-DF259; DF259 integrates, qualifies and publishes. Not the final qualifier. Report: README.md.
- Owner token: df258-b9eb4361d978. Lease claimed 2027-01-01T19:42:29Z, RELEASED 2027-01-01T21:05:10Z with this READY checkpoint; no renewal follows.
- Baseline pin: research/next f8d58d95c803363251259869a1a9f7b46f3cb175 (DF252_COMPLETE DF253_COMPLETE DF254_COMPLETE DF255_COMPLETE
  DF252_DF253_DF254_DF255_INTEGRATED, all leases released), engine blob 462a6a2a.
  Gates there (DF255 raw/gate.txt): fast PASS 343 s; authority PASS 1399 s in full, after a first run that failed one test (TestDF228Partition, repaired there).
- Predecessor slot DF254: DF254_READY e7adf96b, released, integrated in the pin. No recovery needed.

## Candidate
- zeros3.go blob 0b9583334bf4909a4378a8ca80d7e3a5e31ce685 (sha256 451b204b062d143184f0bc7a52a733e585ab0a5f76056d72eefe0a6e0467d11b), zeros3_df258_test.go blob 4b8e820c92c9fa7b2336c519516312e7d46aed53;
  labs zeros3_df258_lab_test.go (tag df258lab), zeros3_df258_ab_test.go (tag df258ab; builds on the pin, too).
- Evidence: raw/tests.txt (with seconds of the new tests), raw/defects.txt, raw/lab.txt, raw/sweep.txt, raw/ab.txt (engine blob 11352d1b: the code of records query is the same), raw/prices.txt. Nothing is pending.
- Not run, by assignment: scripts/validate.sh in any form. Producer sums and the source map are not regenerated; the map's row:
  ("Query plans: samples and leaf facts by digest, joins, orders of joins, late fields, learned prices (`zeros3 records plan`, DF258)", "// 16zz20. ")

## At the merge (section 16zz20 stands before "17. Lifecycle", where the peers' sections do: keep all, in order)
- Changes elsewhere, each a few lines: factsLog.get is split into raw/putRaw (16ze2); mapNode counts loads; volState has plans, loads, loaded; tqPlan.run scans by factScan (16zz9); routes, owner list, error
  table and command of records (plan, analyze).
- No name of this section is one of DF256 (20:15Z), DF257 (20:15Z) or DF259 (20:30Z); checked against what they had pushed then.
- **For 16zz21**: `PlanOrder` answers "given relations with pushed conjuncts, equalities and residual conditions: an order, build sides, estimates". Inputs are numbered; fields go by place. `PlanSampleOf` samples an open
  collection; for a table give a PlanSample of some row groups' rows (one group each), and Hit by your own expressions. No sample: give Rows, and Select if known. It refuses inputs that no equality connects
  (errPlanApart): plan the parts. Keep outer, semi and anti joins outside, as inputs or above. A type of yours (date) must be given as int32 for its fields here.
- **For 16zz18**: leaf facts can serve a scan of collections: qpLeaves.scan gives batches of whole leaves without those that facts exclude; qpLearn.add keeps facts of fields decoded for every row.
- **For 16zz19**: our hash join is a small one in memory and has a role only below `records plan`; spill is yours.
