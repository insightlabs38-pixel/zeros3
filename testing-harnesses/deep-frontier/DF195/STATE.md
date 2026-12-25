# DF195 state

- Status: DF192_COMPLETE DF193_COMPLETE DF194_COMPLETE DF195_COMPLETE DF192_DF193_DF194_DF195_INTEGRATED. Published to research/next by fast-forward.
- Qualification is clean: `fast` and `authority` on the frozen candidate, one start each (raw/gate.txt).
- Owner token: df195-956fd4db07ab. Lease RELEASED at publication, 2026-12-25T20:07:38Z; renewal stopped.
- Baseline pin: research/next 63e85fbd472762db6e36385b430047ce032161ed (DF188_COMPLETE DF189_COMPLETE DF190_COMPLETE DF191_COMPLETE
  DF188_DF189_DF190_DF191_INTEGRATED, all leases released), engine blob 6979dffec88f1e4946e7871ea151e20dbf449f52.
- Predecessor slot DF191: COMPLETE, released, published at the pin. No recovery needed.
- Integrated, each READY on that pin with its lease released: DF192 91bd703f, DF193 30a51f59 (as one reconciled commit, 9a9967b0), DF194 79ccaa5a.
- Source: 38d14d9905273c08d8bf4b96f594461b3756fb19, engine blob e687561ede6df4cdab74ffe2b3c47e942ab2922c; the commit after it holds only this report.
- Taken by this group: pack codecs 16 and 17, **store features `packref3` and `packcode`**, sections 4b7 and 16e2b, `plan-cache/kin`; report fields `nominated`, `pack_held`, `waiting`.
- For the next group: 305 of 3537 tests have no recorded cost, 8.6% against fast's limit of 10%. Whole cold reads of native binaries are 1.9 times as long as on the pin.
- Of DF195's own mission nothing is pending.
