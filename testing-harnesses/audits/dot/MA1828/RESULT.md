# MA1828: two bounded raw staging windows cut short-lived allocation

Prototype after independently qualified MA1826. Parallel raw carry reads into disjoint capped spans in alternating slots; the writer copies into its own buffer before a slot can be reused. Pending preparation still joins on failure. Keep all current hashes, force/visibility checks, and source retirement ordering. Live scratch is bounded by two native staging windows; the experiment actually reserved 8,394,240 B across them. Test-only; no changes to serving or ordinary fallback.

Three rotated pairs with real DF79 packs containing 768 × 64 KiB records, 576 survivors:
- Independent data: median complete-repack allocated bytes 46.65→12.61 MB.
- Official Go-source-derived data: 46.39→12.60 MB.
- Both copied exactly 576 records and wrote 37,787,984 output bytes in every case; all 36 signed ranges after reopen matched.
- Median elapsed times were essentially unchanged; individual pairs varied. This is a ~73% cut in total allocated bytes relative to the already optimized verifier, not a 73% peak-memory or throughput claim.

Needs a real race/cancellation and bounded-stage failure check (MA1830); then separately qualify the narrower raw/hot large-window implementation. Reproduce after applying MA1826 + this test generator to pinned DF79, gofmt, adding the test and using LR596 corpus and ext4 **GOTMPDIR**: `go test -short -v -count=1 -run '^TestMA1828RawStageBorrowedWindows$'`.
