# MA95 reproduction

Pin closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 (actual base SHA256 7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187). Go 1.27.0. Apply only qualified-df41.patch in a separate source checkout. Seek+bulk and node-only diagnostic variants are independent variant selections in code/variants.py. The fan-out patch is a separate harness against the same source, not a production policy, and must not stack with the qualified patch.

Prepare LR54 exact taxi slices and regenerate MA92 signed proof fixtures. PyArrow 21.0.0, NumPy 2.3.5. New Parquet native producer files have one non-null mantissa bit toggled in the middle of a column; all other decoded original input records match. Two codecs, input hashes in raw/pairs.tsv.

    export MA95_ASSETS=/tmp/ma95-assets MA92_ASSETS=/path/to/ma92/assets
    python code/make_pairs.py /path/to/lr54/corpus "$MA95_ASSETS"
    # In a separate source checkout, copy all named tests beside zeros3.go.
    go test -v -run '^TestMA95' zeros3.go physical_test.go streams_test.go extra_test.go signed_test.go signed_pair_test.go
    go vet zeros3.go physical_test.go streams_test.go extra_test.go signed_test.go
    go test -v -race -run 'TestMA95(ValueWindows|NodeFraming|NativeSigned)$' zeros3.go physical_test.go streams_test.go extra_test.go signed_test.go
    go test -run '^$' -fuzz '^FuzzMA95CanonicalNode$' -fuzztime=20s zeros3.go physical_test.go streams_test.go extra_test.go signed_test.go
    go build -o zeros3-qualified zeros3.go
    go test -c -o ma95.test zeros3.go physical_test.go streams_test.go extra_test.go signed_test.go
    GOMAXPROCS=1 GOGC=100 ./ma95.test -test.run '^$' -test.bench '^BenchmarkMA95(Cursor|Native|Node|ProductionGeometry)$' -test.benchtime 35ms

All read-speed numbers are local parsing/dispatch/replay on verified original data; candidate and base share fetch source and costs. The native parsed-recipe baseline intentionally isolates the affected code, excluding public network, disk and adapter parse overhead. Use core pinning, alternate runs. Fan-out harness alone: apply experimental-fanout-harness.patch in a separate DF41 checkout then run go test -v zeros3.go fanout_test.go. Its storage model counts unique components plus full recipe bytes, not pack page allocation or S3 bill. Point component bytes and count are native exact recipe read paths; no simulated removal.
