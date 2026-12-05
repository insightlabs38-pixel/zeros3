# MA94 reproduction

Source DF41 closed 0b19341d42fc7d41d35b5f1b88e9794040a7d427; expected SHA256 7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187. Use Go 1.27.0. The stacked patch starts with the qualified MA92 source hash bc04c051a9621a17557b49520086b6ed7359345ea9df6118d2412b7b48dd62d7; it is an alternative and must not be stacked on top of the DF41 primary patch. The optional padding storage experiment applies directly to DF41. No production branches were changed.

Regenerate MA92 native files from its fixture instructions. Use the same fixture directory for MA94, and add the two non-repeating nested definition files:

    python code/make_depth.py /tmp/parquet-assets
    export MA92_ASSETS=/tmp/parquet-assets
    # With the exact source checked out and the chosen patch verified/applied:
    cp /path/to/MA94/code/*_test.go .
    go test -v -run '^TestMA(94|92Native|92Physical)' zeros3.go physical_test.go hybrid_test.go depth_test.go prefix_test.go signed_test.go
    go test -race -v -run '^TestMA94(Packing|RepeatAndWidths|Genuine|DeepDefinitions|PrefixPredictor|NativeSigned)$' zeros3.go physical_test.go hybrid_test.go depth_test.go prefix_test.go signed_test.go
    go test -run '^$' -fuzz '^FuzzMA94ValidLayout$' -fuzztime=20s zeros3.go physical_test.go hybrid_test.go depth_test.go prefix_test.go signed_test.go
    go vet zeros3.go physical_test.go hybrid_test.go depth_test.go prefix_test.go signed_test.go
    go build -o zeros3-qualified zeros3.go
    GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o zeros3-linux-arm64 zeros3.go
    GOMAXPROCS=1 GOGC=100 go test -run '^$' -bench '^Benchmark(MA94(Genuine|Controlled)|MA92Round)$' -benchtime=25ms zeros3.go physical_test.go hybrid_test.go depth_test.go

For the optional storage test, set MA94_PADS_DIR to a clean writable directory. Run TestMA94PadBundle with optional candidate first to produce recipes, then with unmodified DF41 and MA94_PADS_READ=1. Stock reader compares decoded whole object and fixed ranges. Does not introduce a new format version or claim savings on unsupported pages.
