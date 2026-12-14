# MA3036 · Real packed-destination import holdout for typed manifests

MA3034 verified that borrowing small record bytes and consuming
validated binary rows are independent. Compare baseline,
scratch-only, typed-only, both and A/A on the actual warmed
packed import path instead of only inspect/verify. Exercise
repeat full and changes-only delta import after qualifying
the destination snapshot. Retain real sink proofs, manifest
identity, payload count, and exact restored bytes. No claim
about first-write throughput from this repeat-import holdout.
