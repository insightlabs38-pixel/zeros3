# LR58 reproduction
Use closed DF41 `0b19341d42fc7d41d35b5f1b88e9794040a7d427`, source SHA-256 `7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187`. Use the real SST producers and artifacts in MA86 and MA99 reproduction notes. Match hashes emitted in raw/extract-and-warm.log. Use Go 1.27.0 Linux amd64 and a disposable copy. Do not patch a worktree serving data.
 
    git apply /path/to/MA99/patches/qualified-df41.patch
    C=/absolute/path/to/LR58/code
    python "$C/extract/hook.py" zeros3.go
    python "$C/extract/shadow.py" zeros3.go
    python "$C/extract/trailer-hook.py" zeros3.go
    gofmt -w zeros3.go
    cp "$C"/extract/*_test.go .
    export MA99_SST='/path/to/MA86/selected/*.sst:/path/to/MA99/assets/*.sst'
    export LR58_CORPUS=/tmp/lr58-corpus
    mkdir -p "$LR58_CORPUS" /tmp/lr58-reads /tmp/lr58-run
    go test -v -run '^TestLR58(Extract|WarmNative|Resident|ShadowNative|PackPrice)$' zeros3.go *_test.go
    go vet zeros3.go *_test.go
    go test -race -v -run '^TestLR58ShadowNative$' zeros3.go *_test.go
    go test -c -o /tmp/lr58-run/native.test zeros3.go *_test.go
    for r in 0 1 2; do
      taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 /tmp/lr58-run/native.test -test.run '^$' -test.bench '^BenchmarkLR58ShadowRead$' -test.benchtime=50ms -test.benchmem >"/tmp/lr58-run/$r.txt"
    done
    python "$C/timing-summary.py" /tmp/lr58-run
    (cd "$C/index" && go build -o /tmp/lr58-index archive.go codec.go main.go)
    /tmp/lr58-index validate "$LR58_CORPUS"
    /tmp/lr58-index matrix "$LR58_CORPUS" /tmp/lr58-reads > /tmp/lr58-index.tsv
    (cd "$C/index" && go test -race *.go && go test -run '^$' -fuzz . -parallel 2 -fuzztime 22s *.go)
 
Select exactly MA86 go-snappy-1, go-plain-1, sqlite-zstd-1, rocksdb-zstd, rocksdb_lz4_small, rocksdb_lz4hc_small and MA99 tiny-snappy and wide-none. Native raw has a `shadow` tag then fixture, form, stride, local-trailer, compact, packed, old bytes, new bytes, root bytes, queries, metadata bytes, calls, elapsed ns, input hash. Stock price data uses isolated native CDC/pack pricing and estimates alternative container envelopes separately. No browser download or network service is required to rerun the tests once fixtures are prepared.
