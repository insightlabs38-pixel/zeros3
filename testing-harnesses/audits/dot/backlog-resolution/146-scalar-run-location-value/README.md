# 146: Scalar native locator value lookup

D63-A; held pending better CPU result. Exact DF139 owner `8c8941471b643db3f833a6246fb3f0795041c396`, engine `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`. Three increasingly narrow approaches and final direct value lookup: keep pointer-returning API unchanged, preserve resident/tag-led loader fast path, scalar run-led lookups use validated row scan, choose exact live minimum after rebinding, and rebuild on the same read errors. No format or proof shortcuts. Final tested independent patch retained, not producer-stamped or accepted.

Actual native physical packs constructed from 220k unique authentic ELF 64B slices, overlapping warm/hot run files, separately rebuilt fallback, retired hot, actual resident locator and an actual combined run with overlapping same-tier rows and reverse pack bindings. Each sampled positive payload read is exact; all 160k query results per lane equal existing pointer API. Final same-binary rotating pair panel six repeats, actual median timings and allocation:

| Lane | Legacy ns | Candidate ns | Legacy B/op | Candidate B/op |
|---|---:|---:|---:|---:|
| all positive | 553 | 610 | 162.92 | 81.46 |
| mixed | 308 | 287 | 81.47 | 40.74 |
| negative | 76 | 80 | 0.01 | 0.01 |
| retired hot | 541 | 511 | 116.37 | 81.46 |
| derived fallback | 405 | 476 | 69.83 | 34.92 |
| resident positive | 335 | 291 | 0 | 0 |
| resident mixed | 145 | 146 | 0 | 0 |
| same-run rebound | 238 | 241 | 96.00 | 49.46 |
| same-run retired | 296 | 292 | 96.00 | 49.46 |

First A/B and subsequent paired variants show allocation improvements but changing timing direction; final all-positive and derived-fallback medians regress by ~10%/~18%, other run lanes level or better. No robust general throughput win. Existing API is already allocating zero for resident/negative paths. The remaining per-row allocation is a separate, more direct leaf opportunity: mapped and file-backed readRow share one buffer variable and may force its escape even for native mmap. Test split private buffer scopes, preserve actual checked-copy and fallback semantics, before deciding on the value-returning option. No default, no cumulative work.

Reproduce final code with exact engine and held independent patch, Go 1.27, ZEROS3_LZRC131_ROOT input root from source.sha256. `go test zeros3.go zeros3_backlog_lookup146_test.go -run '^TestBacklogLookup146$' -v`. The earlier raw receipts describe the intermediate caller-owned value and direct locator versions; final direct-panel.txt passes all nine lanes.
