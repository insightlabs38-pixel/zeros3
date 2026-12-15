# F38 state

Status: active
Owner token: f15873eb4b5d5456c969e347c4146e2c
Lease: held, renewed 2026-12-15T07:10:02Z, expires 2026-12-15T08:10:02Z (renewed every 40 minutes while work runs).
Branch: audit/f38-database-columnar-architecture, directory testing-harnesses/audits/F38 only. Branch base 71678f1da (audit base used by F31-F37).
Engine pin: research/next fd67455d9c279035b245be27afa2ca89ae38c463 (DF103_COMPLETE; qualified tree d2829c31, validate.sh fast PASS and authority PASS strict, receipts DF103/raw/qualification.txt; fd67455d9 adds only DF103 docs/receipts over d2829c31). Latest published research/next at claim.
Predecessor: F37_COMPLETE close 2de4719f7 (lease released 2026-12-15T04:56:28Z), verified 2026-12-15T06:30Z: STATE complete, identity on all commits, only F37 dir changed vs base.
Checkpoints: claim; dev cost map, profiles, candidate N1 (recipe cache + zstd table race fix), lab arm L; FROZEN.md (this commit, before held-out).
Next step: build held-out per FROZEN.md, run scored arms (E, N1 interleaved, L, X), then report.
