# MA93 reproduction

The candidate is on closed DF41, one standard-library Go file. Check and apply the selected patch in a clean detached checkout. The parse-once comparator is a separate patch against the same base, not stacked. Go 1.27.0 linux/amd64. Copy the named Go test files beside zeros3.go.

Fixtures: regenerate MA92 native Arrow fixtures and obtain Apache ALP per MA92; use the published LR52 NYC and Arrow samples and LR53 archive-delta bytes; DF41 repository has the Brotli producers in testdata/p7. MA93 adds two fixtures in Python with Arrow 21.0.0 and NumPy 2.3.5. The streaming payload is the exact committed DF41 Google Brotli test stream (hash checked by make_stream.py); its new standard Parquet wrapper is independently opened by PyArrow, whose decoded payload hash is checked.

    export MA92_ASSETS=/path/to/MA92/assets LR52_ASSETS=/path/to/LR52/assets
    export MA93_DELTA=/path/to/LR53/assets MA93_BROTLI=/path/to/DF41/testdata/p7 MA93_ASSETS=/tmp/ma93-assets
    python code/make_pages.py "$MA93_ASSETS"
    git show 0b19341d42fc7d41d35b5f1b88e9794040a7d427:testing-harnesses/z3/brotliz3/testdata/streams/py_flush_q9.br > "$MA93_ASSETS/py_flush_q9.br"
    python code/make_stream.py "$MA93_ASSETS/py_flush_q9.br" "$MA93_ASSETS/stream-py-flush-q9.parquet"
    export GOMAXPROCS=1 GOGC=100
    go test -v -run '^TestMA93' zeros3.go recipe_test.go supplement_test.go signed_test.go
    go test -race -v -run 'TestMA93(RoleSizeLimits|Ownership|ParallelRead|NativeSigned)$' zeros3.go recipe_test.go supplement_test.go signed_test.go
    go test -run '^$' -fuzz '^FuzzMA93PlainFrames$' -fuzztime=20s zeros3.go recipe_test.go supplement_test.go signed_test.go
    go vet zeros3.go recipe_test.go supplement_test.go signed_test.go
    go build -o zeros3-qualified zeros3.go
    go test -c -o ma93.test zeros3.go recipe_test.go supplement_test.go signed_test.go
    ./ma93.test -test.run '^$' -test.bench '^BenchmarkMA93$' -test.benchtime=50ms

Repeat each variant in alternating order, single pinned allowed core. The wide standalone run uses MA93_ONLY=arrow-256w. Input local resident bytes; range timings include component hashing but do not measure physical disk or network. The standalone header dictionary/coded-ID table stores exact bytes and is benchmark-only: no storage format patch, point-read index, or external format is implied.
