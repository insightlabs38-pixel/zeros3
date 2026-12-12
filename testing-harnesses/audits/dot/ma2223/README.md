# MA2223: Integrated remote serving and offload portfolio

Patch pinned DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`; engine blob `490435c2f07ade9716ff12b03a3a378d1ed061da`. Combines MA2213's compact remote read index, full-chunk prefetch skip and bounded disk scratch with MA2218's binary live set and ordered raw digest observer. Use this single patch rather than stacking files that independently refresh the generated source fingerprint.

Qualification: zero-fuzz patch apply and byte-for-byte readback, 14 focus and 13 race tests, both Linux architecture builds, producer identity, and 284 measured signed responses per suite across the included fixtures. Origin verification, exact served bytes, independent clone stub/sidecar hashes and snapshot reopen, existing inline metadata retention, and cache image checks passed. No cross-stub widening, lookup memo, storage format, archive representation or cache budget/default change; no full-root suite claim.

Copy `ma2193_test.go`, `ma2198_test.go`, `ma2209_test.go`, and `ma2218_test.go` from the neighboring audit batches into the patched source. Their stated focus and race matchers, taken in union, reproduce the checks. The receipt lists the precise build hashes.
