Standalone Go 1.27 model of closed DF48-style ordered budget admission; reference audit source MA339 fdd3343cf895fdfdbc84262599bf24793fa29b2517ce6bf9e08ae16c11b92402. GOGC=73, GOMAXPROCS=2, ext4, affinity 5,6.

    go test -v -count=1 -run '^TestLR185' lr185_epochs_test.go
    go test -race -v -count=1 -run '^TestLR185' lr185_epochs_test.go
    go test -run '^$' -bench '^BenchmarkLR185Epoch$' -benchtime=80ms -count=4 lr185_epochs_test.go

For packed-bitmap ablation apply patches/packed-visited-bitmap.patch to a separate copy. Repeat exact/race, use `-bench '^BenchmarkLR185Epoch/100000/' -benchtime=80ms -count=4`, then `-bench '^BenchmarkLR185Cold$' -benchtime=110ms -count=4`. -1 is A/A. Join original bench.log.part-* in order as bench.log, verify its recorded SHA and use code/aggregate.py raw. Model inputs are deterministic and new; no native file or external endpoint is exercised.
