# MA557: retained private packed-record workspace reduces fresh proof allocation

**First native matched result; not selected until pins and focused qualification.** Six test subprocesses, 864 whole deep Verify calls, all exact compared to the untouched verified result and current object. Native current roots show 65 raw packed references for curl and 21 blocked packed references for Lua. Three authentic releases in each history. Optional decoded chunk cache disabled. Candidate exact source 7cf3ddc0f0e565d08db8096e8c573eeefdbd54c8c1f76d1204a6ffba91767362.

| Deep Verify fixture | Stock allocated bytes/op | Reusable-workspace candidate | Reduction |
|---|---:|---:|---:|
| curl, raw packed | 19,731,705 | 6,459,612 | 67.3% |
| Lua plaintext tar, blocked packed | 7,211,031 | 1,712,867 | 76.2% |
| curl, loose control | 14,432,121 | 14,432,201 | not material |
| curl, 12 requested workers | 19,761,869 | 19,736,655 | not material |

Packed CPU initially favored the candidate in both mirrors, but small elapsed differences remain host-sensitive. All original per-chunk, block and whole-object SHA checks, I/O freshness and fallback are untouched; we changed how buffers are allocated, not the source or number of proofs. Existing between-phase freshness and whole-digest suite passed. Next repeat both calibrated pins, relevant signed unchanged-path tests and targeted race/vet/build. Do not infer cold/remote or production-scale timing from this measurement. [Summary](summary.tsv), [raw](first-receipts.log.gz.b64).
