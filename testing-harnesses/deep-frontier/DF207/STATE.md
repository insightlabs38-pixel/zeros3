# DF207 state

- Status: DF204_COMPLETE DF205_COMPLETE DF206_COMPLETE DF207_COMPLETE DF204_DF205_DF206_DF207_INTEGRATED. Published to research/next by fast-forward.
- Qualification is clean: `fast` and `authority` on the frozen candidate (raw/gate.txt).
- Owner token: df207-9c45c6386587. Lease RELEASED at publication, 2026-12-26T10:54:54Z; renewal stopped.
- Baseline pin: research/next ae0cc03af3cb84f90287afda880d2e6692c42d1b (DF200_COMPLETE DF201_COMPLETE DF202_COMPLETE DF203_COMPLETE
  DF200_DF201_DF202_DF203_INTEGRATED, all leases released), engine blob 9cb43f3406708eaf6931edd6bacb4a437a1b434d.
- Predecessor slot DF203: COMPLETE, released, published at the pin. No recovery needed.
- Integrated, each READY on that pin with its lease released, by merge: DF204 d097cffe, DF205 8b2c9989, DF206 a628c3e2.
- Source: 82a79286118536be935d73d0e7ea1b4e3ca3d8f0, engine blob 367e0d4cf7129644c1a54e30b5a637db4be4da66; the commits after it hold only this report.
- Taken by this group: sections 16zj2, 16zx, 16zx2, 16zx3; **store feature `roottxn`**, `journal/roots-*.zrp`, transaction row kind 16; `views/`; routes `/_zeros3/v1/view` (`/read`, `/extents`), `/_zeros3/v1/stage`;
  commands `view`, `stage`, `capture diff|keep|revert|delete`, `tree revert`, `volume revert`; discovery `transaction` 2, `capture` 2, `views` 1, `stage` 1; bucket names `view-UUID`, `stage-UUID`.
- 306 of the 3107 tests that fast selects have no recorded cost, 9.8% against its limit of 10%: a next group has to add those of its new tests before the gate.
- No successor is started. Of DF207's own mission nothing is pending.
