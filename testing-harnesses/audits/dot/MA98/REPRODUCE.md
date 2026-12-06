# MA98 reproduction

Use exact closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 (source SHA256 7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187), Go 1.27.0 amd64. Prepare the MA96 native Arrow files, LR57 custom-S2 Snappy Go Parquets and MA93 1,120-page Arrow fixture. The fixture-only producer pins parquet-go v0.33.0, which writes the independent Compact Thrift controls and verifies the real page index ranges. No engine dependency is added.

    export MA98_THRIFT=/tmp/ma98/thrift MA98_INDEXES=/tmp/ma98/indexes
    export MA98_S2=/tmp/lr57/physical-s2
    export MA98_PARQUET='/tmp/ma96-assets/snap-*.parquet:/tmp/lr57/physical-s2/*.parquet:/tmp/ma93-assets/arrow-*.parquet'
    mkdir -p "$MA98_THRIFT" "$MA98_INDEXES"
    (cd code/producer; go run -buildvcs=false . "$MA98_THRIFT")
    (cd code/producer; go run -buildvcs=false . indexes "$MA98_INDEXES" '/tmp/ma96-assets/snap-*.parquet' '/tmp/lr57/physical-s2/*.parquet' '/tmp/ma93-assets/arrow-*.parquet')
    # In a disposable DF41 copy:
    cp /path/to/MA98/code/{thrift98,reference98,indexes98,signed98}_test.go .
    go test -v -run '^TestMA98' zeros3.go *_test.go
    git apply --check /path/to/MA98/patches/qualified-df41.patch
    git apply /path/to/MA98/patches/qualified-df41.patch
    go test -v -run '^TestMA98' zeros3.go *_test.go
    go vet zeros3.go *_test.go
    go build -o zeros3-audit zeros3.go
    go test -race -v -run '^TestMA98(Scalars|Producer|NativeIndexes|NativeMetadata)$' zeros3.go *_test.go
    go test -run '^$' -parallel 2 -fuzz '^FuzzMA98Skip$' -fuzztime=22s zeros3.go *_test.go
    go test -c -o thrift.test zeros3.go *_test.go
    taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 ./thrift.test -test.run '^$' -test.bench '^BenchmarkMA98(Controls|Native|Indexes)$' -test.benchmem -test.benchtime=65ms

For type frequency, run trace.py on baseline zeros3.go; add trace98_test.go and the helper files only to that independent test copy. Do not benchmark instrumentation. The old parser was frozen via reference.py and run alongside the candidate. Tables are ratio:ns/op:B/op:allocs/op:n; interpret native micro timings separately from serialized storage, physical disk or S3 latency. Subsystem inputs in raw are independently produced; full proprietary copies are not distributed. Reproduce producer assets by their pinned provenance.

For the dense physical index lane generate four compatible files with code/deep-producer (same arguments as LR57's Go producer). Use 512/2048-byte page targets. Export indexes with code/producer indexes and point MA98_INDEXES to that directory alone for the 32-span matched comparison. Set MA98_PARQUET to its four files for the full/differential lane. Recipe sizes, real file bodies, and producer hashes are in raw. The selected source is variants.py with fixed prefix; optional outline moves the large-list dispatcher to a separate function. It is not necessary for the selected patch.
