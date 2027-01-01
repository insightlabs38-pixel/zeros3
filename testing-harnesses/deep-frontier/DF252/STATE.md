# DF252 state

- Status: **DF252_READY**. Contributor slot 1 of DF252-DF255; DF255 integrates, qualifies and publishes. Not the final qualifier. Report: README.md.
- Owner token: df252-a280e338cc3d. Lease claimed 2027-01-01T12:01:40Z, RELEASED 2027-01-01T13:58:42Z with this READY checkpoint; no renewal follows.
- Baseline pin: research/next 7498f738db0ae013e84d3e32864b54b44660912d (DF248_COMPLETE DF249_COMPLETE DF250_COMPLETE DF251_COMPLETE
  DF248_DF249_DF250_DF251_INTEGRATED, all leases released), engine blob c6317f4a.
  Gates there (DF251 raw/gate.txt): fast PASS 274 s, authority PASS 1346 s, each on its first run.
- Predecessor slot DF248: DF248_READY c5b05b6a, released, integrated in the pin. No recovery needed.

## Candidate
- Source commit 253c11ef6f6c2c75b98742cde4dfa6d3d91671e1 (the one after it changes only this file). zeros3.go blob 01d41d0e2dbd0a2056994996146ab4fef118282b, sha256 1289eb3d1f8effb0bd471c0e06dce9808021a6a5715dd09e893cec9258fa7cb0;
  zeros3_df252_test.go blob fae5b1454b5027e579a3599ca7d1962539be7859; lab zeros3_df252_lab_test.go (tag df252lab). Tests ran on engine blob ad9f4506, which differs in comments only.
- Not run, by assignment: scripts/validate.sh in any form.

## Interfaces (section 16zz14; the format is its head comment)
- `VectorIndexDef.Layout` "cells" with `Cell`, `Copies`, version 2; `AnnState` Cells, Entered, Recent, Gone. `AnnCreate/Refresh/For/Search/Verify` and `vectors` take both layouts.
  `AnnQuery.Effort` is cells there; `Budget` (bytes of pages) and the answer's `Short`, `Cells`, `Pages`, `Bytes`.
- Reading together: `Store.recLoad(ctx, n, val, fn)` (values, checked), `ftView.leaves` and `.span` (map leaves, level by level), `annRows.ahead` (what exact distances need), `annGraph.ahead` (a walk).
  All plan through `remotePlanner`; without remote packs they only read in parallel.
- `AnnReader.cellPages`/`cellCache`: pages by digest, bounded by `cellCacheBytes`, shared while they are read. `annRows.exact`: the distance by blocks, or by the row of a binary field.
- **DF253**: codes are `annPoint` throughout; a smaller code changes `cellPutPoints/cellPoints`, `AnnState.Bits`, and `annGraph.least`, which decides what is measured exactly.
- **DF254**: `cellTable.cells` (where a row belongs), `annWriter.enter` (folding), `cellsDue`; cells that grow are not split, and folding writes much (README). `annDiffer` and `annPlan.gather` were split out of
  `annChange` and `annBuild`, unchanged in what they do: take care at the merge.
- **DF255**: admission has `Budget`, `cellCacheBytes`, and `remoteFanout` (8 slots a store hold back wide questions; 32 took a third of the time). `nearAnnOf` passes cells over; `vqAnn.withinCells` answers
  expressions. No rule chooses a layout by itself: the numbers for one are in raw/lab.txt.

## For the merge
- Not regenerated: source map (new section 16zz14), producer sums, test costs (seconds: raw/tests.txt).
- Nothing of DF252 is pending.
