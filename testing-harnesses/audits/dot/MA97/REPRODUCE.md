# MA97 reproduction

Use exact DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 and Go 1.27.0. Retrieve MA96 producer fixtures, MA92 signed fixtures, and MA86's go-snappy-1.sst using those units' reproduction recipes. Create the nine independent S2 blocks with the pinned fixture-only module and verify them with the independent installed C++ libsnappy. The engine still has no dependencies.

    export MA96_ASSETS=/tmp/ma96-assets MA92_ASSETS=/tmp/ma92-assets
    export MA86_ASSETS=/tmp/ma86-assets MA97_ASSETS=/tmp/ma97-assets
    mkdir -p "$MA97_ASSETS"
    (cd code/producer && go run . "$MA96_ASSETS" "$MA97_ASSETS")
    python code/producer/check.py "$MA96_ASSETS" "$MA97_ASSETS"
    # Work in disposable copies of exact DF41 source.
    cp /path/to/MA97/code/*_test.go .
    go test -v -run '^TestMA(96|97)' zeros3.go *_test.go
    git apply --check /path/to/MA97/patches/qualified-df41.patch
    git apply /path/to/MA97/patches/qualified-df41.patch
    go test -v -run '^TestMA(96|97)' zeros3.go *_test.go
    go vet zeros3.go *_test.go
    go build -o zeros3-audit zeros3.go
    go test -race -v -run '^TestMA97(Control|NativeS2|ActualSSTRecipes)$' zeros3.go *_test.go
    go test -run '^$' -fuzz '^FuzzMA97Differential$' -parallel 2 -fuzztime=22s zeros3.go *_test.go
    go test -c -o ma97.test zeros3.go *_test.go
    taskset -c <allowed-core> env GOMAXPROCS=1 GOGC=100 ./ma97.test -test.run '^$' -test.bench '^BenchmarkMA97($|S2)' -test.benchmem -test.benchtime=60ms

The reference test source was extracted from exact DF41 with reference.py before changing any code. For selected source generation use variants.py baseline output bulk lazy rewire reserve adaptive guard, then gofmt. The same tokens accept MA96 qualified source to regenerate its stack. The separate experimental stream replaces a materialized command array with a validated first walk and streaming second walk; generate with bulk verify lazy rewire hybrid stream guard. These alternatives are not cumulative. Variant trials used the same pinned CPU and short, independent alternating processes. The portable benchmark parser writes ratio:ns/op:B/op:allocs/op:n. Compare identical witness fingerprints first. Producer compressed bytes and recipe wire sizes exclude packs; no global compression ratio can be inferred.
