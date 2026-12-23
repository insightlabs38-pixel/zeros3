# 151: Reuse private checked locator-run row scratch

D63-A further direct allocation investigation (146 held scalar value path). Exact owner DF139 `8c8941471b643db3f833a6246fb3f0795041c396`, engine `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`. Initial split between mapped/file-backed stack variables did not eliminate row escape (64 B/op both). Use a pool of private fixed-size row scratch, clear before returning, never pool or alias the returned locRec or file mapping. Existing map copy including fault handling, row CRC, position/tier/pack bounds, statistics and fallback rules unchanged. Applicable both mapped and file-backed actual native runs. No scalar API or persistent format change.

Panel actual native physical 220k authentic distinct ELF 64B records, real persisted run reopened; each row compared against exact native pack index and original readRow. Six rotating paired repetitions, 160,000 native checked row lookups per lane. File-backed control uses the same native run file and metadata without the mapping. Both return exactly the same record and read accounting.

| Lane | Legacy ns/op | Pool ns/op | Legacy B/op | Pool B/op | Allocations old→new |
|---|---:|---:|---:|---:|---:|
| mapped | 153.0 | 143.0 | 64 | 0 | 1→0 |
| pread | 575.5 | 509.0 | 64 | 0 | 1→0 |

Initial stack-separation variant mapped 187→167ns (both 64 B/op), file 511.5→560.5ns (both 64 B/op): no reliable allocation improvement. Pool variant avoids that actual per-row allocation; wall ~7–12% lower in this paired leaf probe, not whole-request claim. Full actual locator lookup and retire/fallback/duplicate controls are retained; no row verification skipped. Additional concurrent checked-row tests and final producer/replay receipts below.

Reproduce with Go 1.27 and pinned engine/patch, historical ELF input with matching source.sha256, ZEROS3_LZRC131_ROOT; `go test zeros3.go zeros3_backlog_lookup146_test.go zeros3_backlog_locator151_test.go -run '^TestBacklog(Locator151|Lookup146)$' -v`. Source-level prior candidate separately held, not stacked. No cumulative work.

Final accepted independently: ordinary and strict-retire native row plus nine scalar lookup lanes (actual warm/hot overlapping runs, mixed, miss, retired, fallback, resident, same-run rebound/retire) pass; actual mapped/pread row race panel with concurrent checked reads passes. Exact regenerated producer identity and byte-identical patch replay pass (blob in raw/patch-replay.txt). No full campaign gate.
