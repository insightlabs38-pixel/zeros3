# DF192 state

- Status: **DF192_READY** (contributor slot 1; group DF192-DF195). Report: README.md.
- Owner token: df192-1d897487a5ba. Lease RELEASED 2026-12-25T19:15:54Z; renewal stopped.
- Baseline pin: research/next 63e85fbd472762db6e36385b430047ce032161ed (DF188-DF191 COMPLETE and INTEGRATED, all leases released), engine blob 6979dffec88f1e4946e7871ea151e20dbf449f52.
- Predecessor slot DF188: READY 6fe12d6f, released, integrated in the pin. No recovery needed.
- Scope: **online discovery across families**. A slice of the scheduler (13d4) models the changed families and the numbered directories next to them, nothing else; matches with other families wait for a
  whole-store slice, which a store that removes nothing never runs. Pin, six families of large files, one release at a time: 74.2 MB under numbered directories, 82.3 under digests, 107.1 under words (raw/dev.txt).
- Invariant: nominations only add candidates to a slice. Sketches are disposable (plan-cache), eligibility, proofs, prices and retention are unchanged; names that already work are planned as before.
- Compared: windowed targets (over 32 MiB) with unverified candidates and one base; small contents inside large ones (sampling levels differ); both are smaller or partly served by pack references.
- Seam: nominations enter rgBuild as ordinary nodes. DF193 (forms), DF194 (reads) and DF195 (choice, scheduling policy) need nothing from it.
- Candidate: engine blob 442d540941b543fc96a38125eac711ece26ec6f0, zeros3_df192_test.go, docs/OPERATIONS.md, one row of testing-harnesses/z4/c1/srcmap.py. No gate was run; nothing of the mission is pending.
