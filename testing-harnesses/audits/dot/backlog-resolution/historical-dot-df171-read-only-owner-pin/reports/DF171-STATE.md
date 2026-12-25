# DF171 state

- Status: DF168_COMPLETE DF169_COMPLETE DF170_COMPLETE DF171_COMPLETE DF168_DF169_DF170_DF171_INTEGRATED. Published to
  research/next by fast-forward.
- Owner token: df171-99381d2da30e. Lease RELEASED at publication, 2026-12-24T15:45:45Z; renewal stopped.
- Baseline pin: research/next d1a28c22cf0b015fd092b84dac042dd77a237f44 (DF164_COMPLETE DF165_COMPLETE DF166_COMPLETE DF167_COMPLETE DF164_DF165_DF166_DF167_INTEGRATED,
  all leases released), engine blob ca04c184dc20f8353691dccc71b1bb361f26540d.
- Predecessor slot DF167: COMPLETE, released, published at the pin. No recovery needed.
- Merged, each READY on that pin with its lease released: DF168 a14b2b0b, DF169 88a0c5dd, DF170 3d50e1ca.
- Source: 7e3d6e140ea1cc888e178735a25af755439522ac, engine blob 2a7608a9575728e0673302e294c4d5ef7aaf299a; the commit after it holds only this report.
- Gates (raw/gate.txt): fast passed on that engine. authority was started once, on the engine before it: 1 of 3181 failed, a defect of DF171, corrected and covered by a focused strict run.
  It was not run again as a whole, so authority is a failed gate with a focused correction, not a clean run.
- Taken by this group: no format, store feature, section number or route. Derived files: locator runs `ZSLRUN02` (DF169), ledger `ZPF2` (DF168), `plan-cache/progress` magic `ZOP1` and cache kind `G` (DF171).
- For the next group: 305 of 3306 tests have no recorded cost, 9.2% against fast's limit of 10%. Keep VALIDATE_LOG_DIR short (sockets). DF167 reported that TestDF80Readahead/random fails natively; not rechecked here, no gate runs it so.
- Nothing pending.
