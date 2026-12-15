# MA3964: conservative bounded-selector guard at real stage floor
Only experimental comparison, not a production default. Compare
stock, unconstrained experimental mask, then mask guarded by stock's
actual stage gate. Equal selections do one gate pass. If stock must
defer for space, preserve that stock result. If a later candidate
check sees new pressure, re-check stock instead of relying on an
older availability observation. Keep actual pack source/reclaim,
stage, fully dead, durable writes and admission semantics.
Same real ext4 pack/controlled-free-space fixture as MA3950, real
write/storage counters and exact reopened survivors. Demand no
worse retained logical or allocated bytes under fixed headroom and
unmodified unconstrained behavior under abundant space. Repeated
availability reads could cost CPU; moving pressure remains a
separate holdout, not implied by this fixture.
