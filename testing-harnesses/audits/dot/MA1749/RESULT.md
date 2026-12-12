# MA1749: reuse payload bytes already read with a local pack table

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Test-only comparisons: stock, reuse only completely covered payload spans, and also reuse overlap with a missing suffix read. Existing block hash verification runs on every decoded block. Remote bodies, formats and all checks are unchanged.

All 1,620 signed ranges exact on B5 text, a Go SSA source tar, and Linux gofmt ELF (LR581 inputs), with the decoded cache disabled, and near-start 4 KiB, later 4 KiB, and 48 KiB requests. Complete-cover reuse removed one call out of 24 on the near-start source-tar fixture only. Suffix reuse reduced near-start 4 KiB file bytes by 5.6%, 20.9% and 5.4% respectively; later ranges were unchanged or within 0.6%; 48 KiB saved 2.8–12.7%. No reliable handler-time improvement across fixtures. Other than one source-tar lane, allocated bytes and file-call counts did not materially fall.

Do not add this to the fit guard. It avoids duplicate already-fetched bytes, not the second I/O in the common case. Reproduce with the pinned full root suite, LR581 inputs, `test-only.patch` and `go test -short -run '^TestMA1749BlockedHeaderPayloadReuse$' -count=1 -v`. File-boundary bytes are not physical traffic.
