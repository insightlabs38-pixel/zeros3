# MA108 reproduction

Use Go 1.27.0, the exact measured DF41 engine stack through LR62, and native DEX/CLR fixtures from MA100/LR59/LR60/LR61. Source shaping and timing are native, not generated production-traffic claims.

    C=/absolute/path/to/MA108/code
    P=$(mktemp -d)
    mkdir -p "$P"/{profile,matrix,base,final}
    cp /path/to/LR62-source.go "$P/base/zeros3.go"
    python "$C/profile108.py" "$P/base/zeros3.go" "$P/profile/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,profile108_test.go} "$P/profile/"
    (cd "$P/profile" && go test -v -run '^TestMA108NativeShape$' zeros3.go *_test.go)
    python "$C/variants108.py" "$P/base/zeros3.go" "$P/matrix/zeros3.go"
    gofmt -w "$P/matrix/zeros3.go"
    python "$C/final108.py" "$P/base/zeros3.go" "$P/matrix/zeros3.go" "$P/final/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,walk105_test.go,candidate_metadata108_test.go} "$P/final/"
    cp "$C"/{native100_test.go,sinks101_test.go,walk105_test.go,baseline_metadata108_test.go} "$P/base/"
    for v in base final; do (cd "$P/$v" && gofmt -w zeros3.go && go test -c -o "../$v.test" zeros3.go *_test.go); done

For matrix runs include metadata108_test.go (not a baseline/final test wrapper) alongside native100_test.go, sinks101_test.go and walk105_test.go. Isolate selectors MA108_RESERVE=8192,32768,131072, MA108_GROUP=1 and MA108_QUARTET=1. Defaults are the wrapper matrix baseline. Use the actual immutable base binary for whole-fidelity checks and final timing. Set MA100_MANAGED to the four benchmark DEXs and compare base/final on a single pinned CPU, five process rounds, GOMAXPROCS=1/GOGC=100, -test.bench '^Benchmark(MA108Walk|MA100NativeManaged)' -test.benchtime=3x. Include the full native release set for compare96.py and the separate generic read/metadata tracer.

Re-run focused managed historical tests, two fidelity race suites, standalone vet and standalone single-file build on the selected source.

The preferred encode-only patch adds no public walk options. Generate it from the separate broad delayed version:

    mkdir -p "$P/encoder"
    python "$C/encoder108.py" "$P/final/zeros3.go" "$P/encoder/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,walk105_test.go,encoder_metadata108_test.go,emit106_test.go} "$P/encoder/"
    (cd "$P/encoder" && gofmt -w zeros3.go && go test -c -o ../encoder.test zeros3.go *_test.go)
    "$P/encoder.test" -test.v -test.run '^Test(MA106NativeSinkContract|MA108(MetadataTrace|DelayedReservation)|MA100NativeManaged)$'

The encode-only walker benchmark explicitly exercises the initial encode walk. Its whole decode control must keep the old allocation policy. Use the same fresh-process schedule and exact source set as above. Replay trace identifiers from TestMA106NativeSinkContract remain directly comparable to the native physical receipts in MA106.
