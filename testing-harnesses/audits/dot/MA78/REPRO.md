# Reproduce MA78

Pin DF40 `71441eebdf2d614abc7c912fd19a150460d65c1b` and verify
`raw/source.sha256`. The exact nested test uses public LR47 sources ra,
rc and rb, their held-out attention0 rows. Use the same acquisitions as
`../LR47/REPRO.md` and point `MA78_CORPUS` at the resulting directory.
Source bytes are hashed again in the Go harness.

1. Base uses the pinned engine and all test files except
   `ma78_flight_test.go`. Candidate uses `patches/integrated.patch`
   and all tests. Set `MA78_REQUIRE_JOIN=1` for the candidate only.
   Run `go test -run '^TestMA78' -v zeros3.go ma78*test.go` and compare
   every `ma78-exact` transcript. The cold pack tests reopen independent
   stores so one head count cannot prime the next. Read logs distinguish
   three model objects / two dependencies and three cache budgets.
2. Run the candidate under `-race`. Also use the corresponding pinned
   native root test files and original Z4 model fixtures for the targeted
   store/lifecycle suite. Whole archives and their original ranges remain
   authenticated. Re-run single-file build and vet.
3. Run `BenchmarkMA78Overlap`, `BenchmarkMA78Gather` and
   `BenchmarkMA78Directory` three times in paired alternating order.
   On the cited setup GOMAXPROCS=2 and GOGC=54, with 95–100ms minimum.
   The modelled-latency gather lane uses a synthetic sleep and is not
   used to claim real pack throughput. Summarize with
   `python3 code/medians.py LOG...`.
4. The smaller patches are independent alternatives against the same
   pinned engine. Generate combinations with
   `code/candidates.py baseline.go scratch.go comma_separated_options`
   and gofmt rather than stacking potentially overlapping diffs.
