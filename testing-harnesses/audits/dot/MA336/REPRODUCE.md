Start from MA335 raw zeros3.go SHA-256 535e16a923dd05215d5ac52866d85b218cf406f1088af64c213c8e5c28a5524f.
Apply selected.patch for 864fb4be1977c7fdc7cf70ac6a5f4bffd134faaa2f547997077b83f0b2fdd849. Go 1.27, GOGC=73, GOMAXPROCS=2, ext4, affinity CPUs 5,6 for timing.
Compile ma334_window_test.go against stock and candidate and rotate stock/selected/stock-repeat over three launch orders. Summarize raw/e2e.log with code/aggregate.py. The instrumented commit barrier is not a production throughput benchmark.

    go test -v -count=1 -run '^TestMA336SelectedDecodeParity$' zeros3.go lr182_descriptor_test.go ma336_native_decode_test.go
    go test -short -race -v -count=1 -run '^Test(MA336|MA335EnvelopeDifferential|MA333NativeProjection|MA331IdentityProjection|MA332CompactOrderAndRetained|BulkRestore_UsesBulkAcrossServers)' .
    go vet zeros3.go
    go build zeros3.go
