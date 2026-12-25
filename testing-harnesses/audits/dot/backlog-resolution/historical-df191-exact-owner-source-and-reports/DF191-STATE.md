# DF191 state

- Status: DF188_COMPLETE DF189_COMPLETE DF190_COMPLETE DF191_COMPLETE DF188_DF189_DF190_DF191_INTEGRATED. Published to research/next by fast-forward.
- **Qualification is not clean: `authority` ended with one failure, TestDF152ArchivePlan, which the pin has at the same rate and for the same inputs** (raw/gate.txt). `fast` is clean.
- Owner token: df191-f41a0301cbdf. Lease RELEASED at publication, 2026-12-25T14:35:24Z; renewal stopped.
- Baseline pin: research/next bf6bbafe2f3f4a64895639abbf55a23ae186c085 (DF184_COMPLETE DF185_COMPLETE DF186_COMPLETE DF187_COMPLETE
  DF184_DF185_DF186_DF187_INTEGRATED, all leases released), engine blob 3ffafc0f1eff5536af3eed923a7f96b7bd604fae.
- Predecessor slot DF187: COMPLETE, released, published at the pin. No recovery needed.
- Merged, each READY on that pin with its lease released: DF188 6fe12d6f, DF189 2a92a7ce, DF190 d00eb1a3.
- Source: 21718d1b3b5446656d8da568dadf44aee2d89b43, engine blob 6979dffec88f1e4946e7871ea151e20dbf449f52; the commit after it holds only this report.
- Taken by this group: sections 16zq (DF188) and 16zr (DF191); **store feature `objecttxn`**, journal record 14; commands transaction, rename; `archive import`, `bundle import`, `owner restore` with `-endpoint`;
  /_zeros3/v1/transaction, /_zeros3/v1/root/history; `transaction` and `history` in discovery; error ScopeConflict.
- For the next group: (1) the optimizer's refusal above: about 2.5% of the runs of TestDF152ArchivePlan fail, in each gate that selects it; code/seed152_test.go.txt reproduces it with seeds 5, 46 and 85.
  (2) 305 of 3508 tests have no recorded cost, 8.7% against fast's limit of 10%.
- Of DF191's own mission nothing is pending.
