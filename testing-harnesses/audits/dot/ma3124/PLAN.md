# MA3124 · Separate verify-only estimates from retained warm operations

After MA3123 measures the first-pass nonzero-locality component,
quantify the remaining locality-zero estimates that pin full
`dwDcoreOp` arrays and target slices. `predictSingles` needs only
the estimate. The two actual consumers of `vops` only reuse a single
base's locality-zero program, so compact eligibility and handoff
may be tested separately from ranking or multi-base decisions.

Keep exact estimated scores, operation bytes, fallback and stored
output. Measure allocation during expansion, descriptor residency,
source cache use, and actual low-memory optimizer behavior on the
latest exact owner. No new global memory ledger, format or solver
objective. Don't adopt on descriptor layout arithmetic alone.
