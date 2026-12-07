Start on MA338 combined DF48 raw bd098fc8efca1c376505d4d3f4f2e80b94747f8a9a19e680fbe4488a0a27347c. Apply selected.patch for fdd3343cf895fdfdbc84262599bf24793fa29b2517ce6bf9e08ae16c11b92402. Go 1.27 Linux, GOMAXPROCS=2, GOGC=73, ext4, benchmark CPUs 5,6.

    go test -v -count=1 -run '^TestMA339MemoForgetExact$' zeros3.go ma339_schedule_test.go
    go test -run '^$' -bench '^BenchmarkMA339Forget$' -benchtime=115ms -count=5 zeros3.go ma339_schedule_test.go
    go test -v -count=1 -run '^TestMA339SignedPackedMark$' zeros3.go ma339_schedule_test.go
    go test -short -race -v -count=1 -run '^Test(DF48|MA338SharedParserExact|MA339)' .
    go vet zeros3.go
    go build zeros3.go

Compile both stock/selected with ma339_schedule_test.go and ma339_fixed_fixture_test.go for the fixed-store confirmation. Seed a new disposable local directory once using MA339_STORED_FIXTURE=DIR and MA339_PREPARE_ONLY=1 with TestMA339FixedPackedMark on stock. Close the store, copy that fixture independently for each launch (not hard links), and set MA339_STORED_FIXTURE=CLONE without prepare. Rotate stock/selected/stock-repeat over three rounds. Label launch lines round=N arm=ARM. code/aggregate.py raw reproduces both tables and checks the eight-epoch reuse vectors.
