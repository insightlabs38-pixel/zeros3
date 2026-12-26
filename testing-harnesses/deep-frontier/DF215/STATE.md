# DF215 state

- Status: DF212_COMPLETE DF213_COMPLETE DF214_COMPLETE DF215_COMPLETE DF212_DF213_DF214_DF215_INTEGRATED. Published to research/next by fast-forward.
- Qualification is clean: `fast` and `authority` on the frozen candidate (raw/gate.txt).
- Owner token: df215-4e68977e50b3. Lease RELEASED at publication, 2026-12-26T20:52:51Z; renewal stopped.
- Baseline pin: research/next b1a0a2941f4ba044a4c4be6a3da3548758357cfb (DF208_COMPLETE DF209_COMPLETE DF210_COMPLETE DF211_COMPLETE
  DF208_DF209_DF210_DF211_INTEGRATED, all leases released), engine blob 13e90f420eedb4c0e3563f9919cbaf2fcf467ae9.
- Predecessor slot DF211: COMPLETE, released, published at the pin. No recovery needed.
- Integrated, each READY on that pin with its lease released, by merge: DF213 9ce842e5, DF214 a364b37e, DF212 c1d3175d.
- Source: 980a08ffc221ee8495f0f7b8df891b31ebc0a150, engine blob 57fb5ab3bb14a7bbd6c84ac480afda30296e8156; the commit after it holds only this report.
- Taken by this group: sections 16ze2, 16ze3, 16zj4, 16zz2; routes `/_zeros3/v1/table/`, `/_zeros3/v1/iceberg/`, `/_zeros3/v1/dataset`, `/_zeros3/v1/view/plan`; commands `table`, `iceberg`, `dataset changes|fetch|publish`,
  `view plan`; discovery `tables` 1, `views` 2, `dataset` 1; lease version 2 of views with a selection; `plan-cache/facts`. No store feature, root version or journal record.
- 306 of the 3193 tests that fast selects have no recorded cost, 9.6% against its limit of 10%: a next group has to add those of its new tests before the gate. `go generate .` has to run twice when the source map gets new rows.
- No successor is started. Of DF215's own mission nothing is pending.
