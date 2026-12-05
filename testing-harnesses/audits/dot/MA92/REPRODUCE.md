# MA92 reproduction

Base is closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427; test Go 1.27.0 amd64. Obtain the two already pinned LR54 corpus slices (Isabel pressure and Yellow trip distance) with LR54 instructions. Fixture production uses PyArrow 21.0.0 / NumPy 2.3.5; raw/actual.tsv reports all seven complete Parquet hashes and original encoding metadata; raw/alp.tsv pins the official Apache file and digest. Use its exact contents without re-encoding.

    python code/make_fixtures.py /tmp/ma92-assets /path/to/lr54/corpus
    curl -fLsS https://raw.githubusercontent.com/apache/parquet-testing/09f3cdbde45302f0f0c689c950e465e98a9df960/data/alp_extended.zstd.parquet -o /tmp/ma92-assets/alp_extended.zstd.parquet
    # In a separate exact DF41 source tree, first verify and optionally apply the patch.
    git apply --check /path/to/patches/qualified-df41.patch
    git apply /path/to/patches/qualified-df41.patch
    cp /path/to/code/*_test.go .
    export MA92_ASSETS=/tmp/ma92-assets
    go test -v -run '^TestMA92' zeros3.go physical_test.go alp_test.go signed_test.go
    go test -v -race -run 'TestMA92(Physical|Bool|Splits|DictionaryLimit|OfficialALPOpaque)$' zeros3.go physical_test.go alp_test.go signed_test.go
    go test -run '^$' -parallel 2 -fuzz '^FuzzMA92Split$' -fuzztime 20s zeros3.go physical_test.go alp_test.go signed_test.go
    go vet zeros3.go physical_test.go alp_test.go signed_test.go
    go build -o zeros3-audit zeros3.go
    go test -c -o physical.test zeros3.go physical_test.go alp_test.go signed_test.go
    taskset -c <available-exclusive-core> env GOMAXPROCS=1 GOGC=100 ./physical.test -test.run '^$' -test.bench '^BenchmarkMA92(Page|Round)$' -test.benchtime=80ms

Alternate baseline/candidate orders, save independent process results and compare identical fingerprints first. Page decode includes definition/value conversion but not filesystem reads or decompression; whole tests run native encoder. The two separate timings answer different questions. Direct bool tests retain historical truth normalization for arbitrary nonzero byte patterns. Full original S3 response equality, content addressing and signed reads do not imply logical ALP decoding support. Focused tests only; no whole root suite/production test.
