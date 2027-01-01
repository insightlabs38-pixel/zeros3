# DF257 state

- Status: **DF257_READY**. Contributor slot 2 of DF256-DF259; DF259 integrates, qualifies and publishes. Not the final qualifier. Report: README.md.
- Owner token: df257-a1cb21ab5e21. Lease claimed 2027-01-01T19:43:51Z, RELEASED 2027-01-01T21:27:59Z with this READY checkpoint; no renewal follows.
- Baseline pin: research/next f8d58d95c803363251259869a1a9f7b46f3cb175 (DF252_COMPLETE DF253_COMPLETE DF254_COMPLETE DF255_COMPLETE
  DF252_DF253_DF254_DF255_INTEGRATED, all leases released), engine blob 462a6a2a. Gates there (DF255 raw/gate.txt): fast PASS 343 s; authority PASS 1399 s on the
  second run, after a race in the fixture of TestDF228Partition was repaired.
- Predecessor slot DF253: DF253_READY 3fe6b5bc, released, integrated in the pin. No recovery needed.

## Candidate
- zeros3.go blob 427999f0d0a9a7b44633dac23a0f6135d5915e99 (sha256 2661dc86e93df816c4e4a40953fb50dc1be389b07a035c96f5f1fce8304e41c7), zeros3_df257_test.go blob 8c44883fac788e2dd37810d228c6cb7277ae20e1,
  lab zeros3_df257_lab_test.go blob a7898ba6 (tag df257lab). Nothing of DF257 is pending.
- Evidence: raw/tests.txt (seconds of the new tests for the registry), raw/defects.txt, raw/judges.txt, raw/costs.txt.
- Not run, by assignment: scripts/validate.sh in any form.

## Interfaces (section 16zz19; rules are its head comment). Names begin with bag; they do not meet DF256's (compiled together on cb7e8ac4)
- `bagMemory(ctx, limit, dir, most)`: the budget of a query, which has its context and its spill file; `bagGrant(want)` takes memory from the process (Relate gives it back: `bagGrants.held`). `m.take/charge` may be called from workers, `m.need/page`
  only by the goroutine that pulls.
- `bagOp`: fields, ordered (what the rows come in), next (nil: the end; lent until the next call), close (once or more, at any time), stats. A constructor that fails has closed its inputs.
- `bagHashJoin`, `bagMergeJoin` (m, left, right, `bagJoinSpec{kind, left, right, on, out, build}`): places; `on.uses` and `out` count the left fields, then the right ones; build: the side that is held. BagNotIn is the null-aware anti join.
  Keys: integers and decimals of any scale by value, floats of both widths; an integer and a float are refused.
- `bagGroupBy(m, in, keys, []bagAggSpec{op, field, distinct, name}, hashed)`: no keys: one group; no aggregates: distinct rows. field -1: count(*). Sums are decimal(38,s), avg float64 (the exact mean of numbers rounded once).
- `bagSortBy(m, in, []bagOrder{field, desc, last}, limit (-1: none), skip)`. `bagFilterBy`, `bagPick`, `bagScanOf(m, tqPlan, done)`.
- **DF256**: code/adapter.go.txt gives a RelOp as bagOp and back; compiled and tested on cb7e8ac4 (adapter_test.go.txt). A condition is a `bagCond{uses, eval}`: a relNode's eval fits behind it.
- **DF258**: `BagStats` has the actual rows, bytes spilled, parts, levels and chunks of each operator; `bagMost` is the bound by which `hold` is chosen if a plan does not say. Held side: about 50 bytes a row with two small fields, and 8 to 16 of table.
- **DF259**: errors are errBag (400), errBagMemory, errBagSpill, errBagBusy, errBagOverflow, errBagOrder, errBagDamaged.

## At the merge
- Changed outside of the section: `recordsOp` and `handleRecords` (POST relate), `ownerOps`, `ownRecords`, `writeRecordsError` (five rows), `recordsUsage`, `runRecords`. All are added lines or words in a list. No format, journal record, store feature or root.
- Not regenerated: producer sums, test costs, the source map, whose row would be: "Relations: joins, groups, distinct rows and order in a budget of memory (`zeros3 records relate`, DF257)".
