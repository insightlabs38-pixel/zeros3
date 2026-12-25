# DF195 state

- Status: ACTIVE. Integrator/publisher of DF192-DF195.
- Owner token: df195-956fd4db07ab. Lease expires 2026-12-25T23:46:32Z (renewed before expiry).
- Baseline pin: research/next 63e85fbd472762db6e36385b430047ce032161ed (DF188_COMPLETE DF189_COMPLETE DF190_COMPLETE DF191_COMPLETE
  DF188_DF189_DF190_DF191_INTEGRATED, all leases released), engine blob 6979dffec88f1e4946e7871ea151e20dbf449f52.
- Predecessor slot DF191: COMPLETE, released, published at the pin. No recovery needed.
- Scope: **admission of delta planning by what the pack already holds.** On the pin the serving optimizer makes most families larger and slower than packs alone at 1.2-3 times the CPU;
  it pays only where a family outgrows one pack or repeats little. Slices of the scheduler get a bound per family, known from fingerprints before any delta is built. Baselines: pin with the optimizer on and off.
  Second part: the refusal of TestDF152ArchivePlan (a record of the model that the plan no longer needs still stands on a content) becomes a wait with a release (DF41), not a failure.
- Invariants: bytes, records, formats, features and the explicit `authority optimize` stay as they are; existing deltas are kept; no flag.
- Seam: `generate` after the fingerprint index; `apply`'s refusal; `OptSliceReport`. Nothing reserved.
- Own part done and tested (raw/tests.txt); engine frozen for the merge.
- Merged: DF194 79ccaa5a, DF192 91bd703f, DF193 30a51f59 (one reconciled commit). Integrated tests done; frozen candidate: the commit that has this line. Remaining: fast, authority, report, publication.
