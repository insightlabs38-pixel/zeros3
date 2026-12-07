Start from selected MA334 zeros3.go SHA-256 fb290f0754e38dc97a3ca5cba852b3c20ed1a897d498a858dd08bad3cb9c837a. Apply selected.patch for 535e16a923dd05215d5ac52866d85b218cf406f1088af64c213c8e5c28a5524f. Go 1.27, GOGC=73, GOMAXPROCS=2, local ext4, affinity 5,6.
 
    go test -v -count=1 -run '^TestMA335EnvelopeDifferential$' zeros3.go ma335_envelope_test.go
    go test -run '^$' -bench '^BenchmarkMA335Envelope$' -benchtime=100ms -count=5 zeros3.go ma335_envelope_test.go
    go test -short -race -v -count=1 -run '^Test(MA335|MA334CaptureOwnership|MA333NativeProjection|MA332CompactOrderAndRetained|BulkRestore_UsesBulkAcrossServers)' .
    go vet zeros3.go
    go build zeros3.go

For the same signed mixed native-window workload from MA334, compile code/ma334_window_test.go against stock and selected independently and rotate stock/selected/stock-repeat over three launch orders. Collect raw e2e.log and parse with code/aggregate.py. The forced-GC barrier fixture is a relative allocation test, not production tail-latency evidence.
