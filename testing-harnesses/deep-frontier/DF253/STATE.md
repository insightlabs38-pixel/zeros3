# DF253 state

- Status: **DF253_READY**. Contributor slot 2 of DF252-DF255; DF255 integrates, qualifies and publishes. Not the final qualifier. Report: README.md.
- Owner token: df253-9cb35c3393db. Lease claimed 2027-01-01T12:06:12Z, RELEASED 2027-01-01T13:31:51Z; no renewal follows.
- Baseline pin: research/next 7498f738db0ae013e84d3e32864b54b44660912d (DF248_COMPLETE DF249_COMPLETE DF250_COMPLETE DF251_COMPLETE
  DF248_DF249_DF250_DF251_INTEGRATED, all leases released), engine blob c6317f4a.
  Gates there (DF251 raw/gate.txt): fast PASS 274 s, authority PASS 1346 s, each on its first run.
- Predecessor slot DF249: DF249_READY 735c655b, released, integrated in the pin. No recovery needed.

## Candidate
- zeros3.go blob 101f1aefe24d1e354d93465fcb1320becaa9d5ab (sha256 fb452efea14f6b1eec3d0d2e8ae39901fb380832ab0299af1f52198eb5d270ae), zeros3_df253_test.go blob b5e34b7116079c8089e3f657eb92b0d625548d5a, lab zeros3_df253_lab_test.go (tag df253lab).
- Evidence: raw/tests.txt (seconds of the new tests for the registry), raw/defects.txt, raw/lab.txt, raw/judge.txt, raw/proto.txt, raw/sparse.txt. Nothing is pending in this assignment.
- Not run, by assignment: scripts/validate.sh in any form. Producer sums and the source map's lines are not regenerated; the map's row is in srcmap.py.

## Interfaces (section 16zz15; the format is its head comment)
- `QuantCreate(ctx, QuantIndexDef, AnnRefreshOptions)`, `QuantRefresh`, `quantFollow` (transactions), `QuantOpen`, `QuantFor`, `QuantVerify`, `QuantReader.Search(ctx, t, QuantQuery)`.
- **For DF255's exact way by codes**: `QuantReader.Bounds(value, sure)` gives per cell `(tuple, least, most)` in the metric's units; only `sure` may exclude a row. `Search` with `Complete` does the whole of it.
- **For a price before reading**: `Cells()`, `Cell(c)` (rows, and the keys of its pages in the index; their digests are in the map). Of a question: the pages of `effort` cells' routes, then of most of the same cells the
  rest, then 12-20 rows. `QuantAnswer` says what was looked at; `cost()` puts it in distances of whole vectors.
- **For DF252's reading together**: all pages go through `quantIndex.read(pieces, fine, io)`, twice a question for up to 256 cells; on the pin that is four reads at a time. Put `recLoad` there, and remote packs take three rounds.
- **For DF254**: a refresh writes whole cells of changed rows; a tail of recent rows would be a part with a centre of its own that every question reads. A build holds all codes in memory (1.3 GB heap at 1.07M rows, 13 s).

## At the merge
- Shared with the peers' changes (trial merges of c2d59199, 3afece8e, 7cb93c3f: ten or eleven places each, all additions side by side): usage and flags of index-build, `VectorIndexBuild`, `VectorIndexStatus`, `vectorIndex`,
  `vectorRefresh`, `vectorMeasure`, `vqIndexes`. DF252's `layout` is a form of VectorIndexDef; `kind` here is another collection: both can stay, or `kind` takes three values.
- `vqIndexes` offers quant indexes before graphs, and `auto` takes the first whose measured recall is enough: DF255's choice by price should replace that order.
- Changed outside of the section: `idxDerived`, `idxKnow`, `idxNamed`, `indexNext`, `annSource`, `AnnSetReport`, `AnnPrune`, `AnnList` (now `vectorList` with a kind) and 16zz13's life of indexes know both kinds.
