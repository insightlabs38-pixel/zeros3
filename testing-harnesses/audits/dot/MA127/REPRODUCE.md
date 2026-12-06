# Reproduce MA127

Use METHOD.md's exact MA126 source a277087c0358fc3839d0298ec1e34f891bd32f59d5bf18cf8a970acb0802f190 on closed DF44. Apply patches/selected.patch with patch --fuzz=0 -p1, or generate design127.py BASE OUTPUT lazyflat and gofmt. Other flags: base, lazy, half, flat. Check raw/source-sha.tsv for the chosen source.

Go 1.27 linux/amd64. Build zeros3.go with audit127_test.go, physical127_test.go and heap127_test.go. Run TestMA127, compare PACK127 rows through field 6 (field 7 records whether stdlib allocation actually happened). VerifyPackFile reads actual finished files and authenticates their record bytes and context copies. Run TestMA127Live -count=3 and report scoped live heap, not RSS. Run BenchmarkMA127 with GOMAXPROCS=1 and a pinned CPU, -test.benchtime=90ms, five alternating orders of base/lazy/half/flat/lazyflat. stats127.py expects bench-LANE-ROUND.log.

Attach the same tests to the frozen DF44 root source with the selected overlay and run '^Test(DF44|MA127|DF35.*Preset)'. Run the standalone MA127 set under race, go vet zeros3.go and CGO_ENABLED=0 go build -trimpath zeros3.go. Raw logs and control code are retained; the full root suite was not run.
