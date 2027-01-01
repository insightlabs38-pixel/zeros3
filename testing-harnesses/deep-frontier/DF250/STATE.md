# DF250 state

- Status: **DF250_READY**. Contributor slot 3 of DF248-DF251; DF251 integrates, qualifies and publishes. Not the final qualifier. Report: README.md.
- Owner token: df250-73f904580be3. Lease claimed 2027-01-01T07:08:24Z, RELEASED 2027-01-01T09:29:49Z; no renewal follows.
- Baseline pin: research/next 9df15d5785cf8b538df4eba2d986efd1df62c1fb (DF244_COMPLETE DF245_COMPLETE DF246_COMPLETE DF247_COMPLETE
  DF244_DF245_DF246_DF247_INTEGRATED, all leases released), engine blob 022cfe98.
  Gates there (DF247 raw/gate.txt): fast and authority PASS on the frozen binary, each after a first run that failed through its log directory.
- Predecessor slot DF246: DF246_READY 8011d3a6, released, integrated in the pin. No recovery needed.
- Section 16zz12 and the seam as DF251 proposed.

## Chosen (section 16zz12 of zeros3.go, its head comment is the contract)
- The selected rows first, as a set of keys (ranges, index of values or scan, 16zz9); all measured if that costs no more than a walk; else a walk through the
  predicate's subgraph, started at selected rows, widened until the k best are stable, with a budget in rows measured exactly, then exact.
- raw/policy.txt: why not oversampling by the share of selected rows, nor measuring every node met.

## Candidate
- zeros3.go blob b6d2abcda67c4804968e03f9f769e68fceccce54 (sha256 a72997b530921284...); tests zeros3_df250_test.go, lab zeros3_df250_lab_test.go (tag df250lab).
- Evidence: raw/tests.txt (20 tests normal and retire-all, race), raw/defects.txt (28 of 28), raw/policy.txt, raw/lab.txt. Fast and authority were not run.

## Interfaces
- `s.RecordsNearest(ctx, *RecordsNearest)`, POST records/nearest, `records nearest ID FILE`; `Complete` says whether every selected row was measured.
- Two seams, both variables: `nearVectorsOf` (measures rows: DF248's `Nearest{Only}`) and `nearGraphOf` (`nearGraph`: DF249's primitives). **The glue for both is
  written**: code/compose/vectors.go.txt, graph.go.txt; tested on c4c63a79 and d2488eb0, compiles on both READY trees. New since 07:35Z: `nearVectors.price`, `nearGraph.read`.
- `nearBinary` (a field of `binary`) is the local stand-in for DF248's vectors and goes at the merge; the metrics and bits are DF248's.
- `nearExact`, `nearNodePrice`, `nearLinkPrice` and the adapters' constants are prices of DF249's walk against DF248's blocks: to be measured again when either changes.
- In 16zz9: `tqOpen` (opens and plans), `tqPlan.judge/decode/ready/reads`, `RecordsQuery.each` (selected rows to a function, unsorted).

## Left to DF251
- Producer sums, source map, test costs; `nearBinary` goes; gates on the combined tree. Nothing of DF250 is pending.
