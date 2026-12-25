# 1010 — exact native raw-row direct ordinal reference

Successor to 1008's held slowdown, same healthy ordinary native geometry and original exact owner. All twelve trials passed deep, exact full native chunk/manifest membership, 4,096 independent negative digest controls per trial and actual sealed physical primary equality before/after reopen. The direct producer now uses native verified raw manifest rows, verified snapshot root table, and a single full digest lookup with live locator row and length comparison rather than decoding hex and separately looking up the primary. No new storage format or production logic.

| Mode | Phase | Native digest arrays | Direct bit arrays | Native cumulative alloc | Direct cumulative alloc | Native median wall | Direct median wall |
|---|---|---:|---:|---:|---:|---:|---:|
|many|sealed|486,112 B|3,984 B|9.137 MB|2.045 MB|42.97 ms|12.64 ms|
|many|reopened|486,112 B|3,968 B|9.137 MB|2.044 MB|17.42 ms|13.73 ms|
|shared|sealed|486,112 B|2,736 B|9.118 MB|2.044 MB|23.13 ms|11.54 ms|
|shared|reopened|486,112 B|2,720 B|9.118 MB|2.043 MB|14.89 ms|9.73 ms|

All zero fallback, 4438 verified manifest identities, 4438 distinct or 160 shared chunks. Genuine physical dead primaries 6940 and6258. Roughly 77.6% lower measured cumulative allocation; the sealed many native wall panel was noisy (20–52ms), so do not generalize the 3.4x median ratio. Reopen and shared arms also show favorable medians, contrasting 1008's universal slowdown. Exact raw-row and immutable locator membership is a serious candidate for a read-only memory pressure pass, but the native full scan includes more root categories and journal validation. This is not equal proof scope, total process peak, a replacement for GC, or an adopted production optimization. Paged nodes, packed representations, multipart and volume roots, dependency expansion, and coherent mutable generation ownership remain prerequisites. Full current native authority and deletion proofs unchanged.
