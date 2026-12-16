# MA4178: sparse Zstd mode heads with one-way exact dense fallback

MA4164 confirms the size benefit on short genuine frames, but dispatch-only
timings vary. On the already-qualified MA4160 ring/history policy, keep fully
keyed open-addressed heads only when complete decoded coverage is known,
≤384KiB, and the table is at most half the dense head bytes. Preserve the
original hash width, position ring, chain distance and emitted coding.
Bound sparse insertion work by a fixed probe cap, then migrate every occupied
head to dense exactly once before proceeding. Verify that normal and deliberately
forced low test caps leave historical predecessor matches intact on genuine
inert writer captures. Include long, concat/partial restart and no-model
controls. This is a prototype, not a stacked producer stamp or default patch.
