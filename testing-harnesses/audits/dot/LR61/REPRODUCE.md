# LR61 reproduction

Prerequisites: Go 1.27.0, the exact engine stack through MA105, Python 3, and the native inputs from MA100/LR59/LR60 plus AntennaPod 3.13.0. See raw/corpus-download.tsv and raw/corpus-dex.sha256 for exact APK URL and hashes. Extract classes.dex without executing the APK. Repo stores no applications or full PDFs.

    p=/absolute/path/to/working-dir
    C=/absolute/path/to/LR61/code
    mkdir -p "$p"/{observed,matrix,final}
    python "$C/observe.py" /path/to/measured-MA105.go "$p/observed/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,tape61_test.go,lookup61_test.go} "$p/observed/"
    (cd "$p/observed" && go test -c -o ../lookup.test zeros3.go *_test.go)
    export MA100_MANAGED='/fixtures/*.dex:/official-releases/*.dex'
    LR61_PARAMS=k1,k2,k3,k4,a12,a18 "$p/lookup.test" -test.v -test.run '^TestLR61(NativeTape|LookupNative)$'
    LR61_PARAMS=a12 taskset -c 8 env GOMAXPROCS=1 GOGC=100 "$p/lookup.test" -test.run '^$' -test.bench '^BenchmarkLR61Directory/(decode|prepare)/.*/k0-a12/(string|type|method)-k[1234]/' -test.benchtime=5x -test.count=3

Generate the runtime-switch research matrix with integrate.py and replay61.go.inc and copy native100_test.go, sinks101_test.go, whole61_test.go and proof61_test.go to the matrix dir. Use LR61_MODE=base,radix,wide,thin,rank, each isolated. Compare to the immutable external MA105 baseline, not only the wrapper matrix baseline. Preprocess only test source; no instrumentation in the final engine patch.

    python "$C/final61.py" /path/to/measured-MA105.go "$C/replay61.go.inc" "$p/final/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,candidate_proof61_test.go,candidate_sort61_test.go} "$p/final/"
    (cd "$p/final" && gofmt -w zeros3.go && go test -c -o ../final.test zeros3.go *_test.go)
    "$p/final.test" -test.run '^Test(MA100NativeManaged|LR61(RankSortPreservesWidths|DirectoryProof))$' -test.v > "$p/final-exact.log"
    python "$C/compare96.py" "$p/base-exact.log" "$p/final-exact.log"

For whole benchmarks set MA100_MANAGED to Loop 2.3.2, Calendar 24, KISS 229 DEX1/2 and AntennaPod. Alternate immutable baseline and final binary order across 5 separate processes and use -test.bench '^BenchmarkMA100NativeManaged/decode' with -test.benchtime=3x, GOMAXPROCS=1 and GOGC=100. A single study includes root managed tests, two race-enabled fidelity suites, standalone vet and executable build.
