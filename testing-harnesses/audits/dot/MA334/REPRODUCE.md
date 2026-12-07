MA333 parent raw source SHA-256 0440acc96dae0b662a2cbe6051722797e9ae1506153fc5d40245a2483bc483f7. Apply selected.patch for fb290f0754e38dc97a3ca5cba852b3c20ed1a897d498a858dd08bad3cb9c837a. Go 1.27 Linux, GOGC=73, GOMAXPROCS=2, ext4, affinity CPUs 5,6.
Compile ma334_window_test.go with parent and selection independently. Alternate stock/selected/stock-repeat and reverse. Each run performs warm-up plus five signed native windows with 12 equivalent objects and one absent key whose CAS bytes are already present.

    go test -v -count=1 -run '^TestMA334CaptureOwnership$' zeros3.go ma334_capture_test.go
    go test -run '^$' -bench '^BenchmarkMA334Capture$' -benchtime=120ms -count=5 zeros3.go ma334_capture_test.go
    go test -short -race -v -count=1 -run '^Test(MA334|MA333NativeProjection|MA332CompactOrderAndRetained|BulkRestore_UsesBulkAcrossServers)' .
    go vet zeros3.go
    go build zeros3.go

Window fields: occurrences per object, equivalent object count, repeat, wall ns, total allocated bytes, live heap above post-GC baseline sampled inside the real signed native commit handler. That forced-GC sample is a reachability measurement, not peak RSS or normal non-instrumented latency. Output counts and CAS bytes are required exact.

For capture-only ablation, apply capture-only.patch to MA333 (raw result SHA-256 7e08b71b0d0a654295a481240096595714fc8ebcff4fa9fe857022ed18ce5808). Use the same harness in two rotating four-arm comparisons; label each launch in ablation.log with round and arm. Use `python3 code/aggregate.py raw` for per-launch and microbenchmark medians. The capture-only patch is a comparator, not an overlay on top of selected.patch.
