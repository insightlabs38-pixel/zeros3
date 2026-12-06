# MA104 reproduction
Use DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 and the measured stack through MA103. Use Go 1.27.0 Linux amd64, disposable source copies and the 15 files in the MA100, LR59 and LR60 holdout notes. Engine tooling has no new dependency.
 
    C=/absolute/path/to/MA104/code
    python "$C/variants.py" baseline.go inventory.go reserve runs sort
    python "$C/lookup.py" inventory.go zeros3.go bucket std ordinal
    gofmt -w zeros3.go
    cp "$C"/*_test.go .
    export MA100_MANAGED='/fixtures/*.dex:/fixtures/*.dll:/release/*.dex:/release/*.dll'
    go test -v -run '^Test(MA100NativeManaged|MA104|LR59NativeReadTrace)' zeros3.go *_test.go
    go test -c -o ma104.test zeros3.go *_test.go
    taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 ./ma104.test -test.run '^$' -test.bench '^BenchmarkMA104(InventoryLookup|EncodeRefs)$' -test.benchmem -test.benchtime=80ms
 
Keep the separate controls when comparing. The coarse-bucket test is candidate-only; leave it out of a baseline with no bucket implementation. compare.py normalizes the 90 full ordered component/wire receipts; normalize file path prefixes before comparing raw trace text, not input SHA-256. Re-run pinned historical root tests with managed fixture directories present for compatibility and lifetime gates.
