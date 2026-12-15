# MA3920: reconstruction planner bundle qualified

One forward/inverse patch from pristine DF108/109 combines MA3894's
wide rank ordering and MA3910's snapshot-local window scratch.
No authority cache, sparse read, rank decision, plan, or format change.

Five ordinary and four race groups passed: wide rank reference, real
relayout plan, B5 relayout/verify, and an exact window-estimator
reference (one portable test in its own phase); the producer check
was ordinary only. Both Linux builds and forward/inverse byte parity
passed. Engine blob: `1b77b8a6d909813356a1904a41162aa035681edb`.

Component evidence is not an additive bundle claim: MA3872 measured
38.35 → 14.42 ms for a wide isolated rank, while MA3892 measured
2.126 MB → 8.5 KB for repeated window probes in isolation. The clean
bundle qualifies exact behavior, not combined end-to-end speed.
