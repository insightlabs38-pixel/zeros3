# MA99 reproduction

Use source from closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427, SHA256 7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187. Use Go 1.27.0 on Linux amd64. Retrieve the previously pinned MA86 Go Snappy, Go NONE and SQLite-derived Zstd Pebble fixtures, the LR54 total_amount byte stream and the LR57 S2-compatible Parquet. This stage's producer pins Pebble v1.1.5 in the harness only.

    mkdir -p /tmp/ma99/producer-work /tmp/ma99/assets
    (cd code/producer && go run -buildvcs=false . /tmp/lr54/corpus/yellow24-total_amount.f64 /tmp/ma99/producer-work /tmp/ma99/assets)
    export MA99_SST='/tmp/ma86-assets/go-snappy-1.sst:/tmp/ma86-assets/go-plain-1.sst:/tmp/ma86-assets/sqlite-zstd-1.sst:/tmp/ma99/assets/*.sst'
    export MA99_PARQUET=/tmp/lr57/physical-s2/s2-best-v1-262144.parquet
    # Work in disposable copies of exact DF41 source.
    cp /path/to/MA99/code/*_test.go .
    go test -v -run '^TestMA99' zeros3.go *_test.go
    git apply --check /path/to/MA99/patches/qualified-df41.patch
    git apply /path/to/MA99/patches/qualified-df41.patch
    go test -v -run '^TestMA99' zeros3.go *_test.go
    go vet zeros3.go *_test.go
    go build -o zeros3-audit zeros3.go
    MA99_SST='/tmp/ma86-assets/go-snappy-1.sst:/tmp/ma86-assets/go-plain-1.sst' go test -race -v -run '^TestMA99(Adapters|StoreProof|SignedReopen)$' zeros3.go *_test.go
    go test -run '^$' -fuzz '^FuzzMA99SSTSplit$' -parallel 2 -fuzztime=22s zeros3.go *_test.go
    go test -c -o sst.test zeros3.go *_test.go
    taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 ./sst.test -test.run '^$' -test.bench '^BenchmarkMA99(Ranges|Encode)$' -test.benchmem -test.benchtime=65ms

Separate lanes use variants.py with once, linear, once links, hash, once linear hash links, and the additional borrow flag. Run gofmt after code generation. Compare exact producer recipe, reachability, CAS bytes, request order and fault behavior before timing. Benchmarks used in-memory authentic CAS components for read CPU and an in-memory builder overlay for encode CPU; real local files, reopen/signed response and durable deep verification are separate correctness lanes. No remote service, object store or I/O latency inference.
