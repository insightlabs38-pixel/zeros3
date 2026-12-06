# MA172: bounded disposable reads for thin bundle base references

**Select the simpler returning-buffer path from LR109.** File
verification and import each own one serial pack handle with bounded
stored/decoded scratch. No base bytes escape the check. Every success
still walks the existing CAS copy order and verifies cryptographic
identity and observed length; virtual fallback consumes the original
physical error with no extra retry. No bundle or pack format changes.

| Actual P4 file path | Before → after median time | Before → after allocated MB |
|---|---:|---:|
| Loose verification | 13.89 → 10.75 ms | 14.83 → 3.38 |
| Raw packed verification | 14.47 → 10.66 ms | 15.08 → 3.63 |
| DEFLATE/raw verification | 17.22 → 11.85 ms | 15.77 → 4.13 |
| Blocked/raw verification | 23.97 → 23.55 ms | 17.75 → 4.20 |
| Blocked/raw idempotent import | 22.33 → 24.72 ms | 17.86 → 4.39 |

Eight rotated pairs per layout. The P2 repeat reproduced the large
allocation cuts and improved all medians, including blocked import
28.03 → 26.68 ms. Do not assert a stable blocked wall improvement.
All verifier and idempotent import statistics matched exactly. The
native suite covers fresh imports, process-kill convergence, missing
or corrupt base references, and exact restoration, including packed
and tiered copies. An authority fixture required eight truly retired
chunks to reconstruct, and rejected incorrect lengths identically.
