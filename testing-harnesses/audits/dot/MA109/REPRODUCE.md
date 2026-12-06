# MA109 reproduction

Use Go 1.27.0 and exact closed DF41-based engine through MA108's encoder-only reservation. Authentic source releases and SHA receipts are in MA100/LR59/LR60/LR61; the newest DEX holdout is AntennaPod 3.13.0.

    C=/absolute/path/to/MA109/code
    P=$(mktemp -d)
    mkdir -p "$P"/{profile,matrix,sections,run8,base}
    cp /path/to/MA108-source.go "$P/base/zeros3.go"
    python "$C/profile109.py" "$P/base/zeros3.go" "$P/profile/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,profile109_test.go} "$P/profile/"
    (cd "$P/profile" && go test -v -run '^TestMA109NativeShape$' zeros3.go *_test.go)
    python "$C/matrix109.py" "$P/base/zeros3.go" "$P/matrix/zeros3.go"
    gofmt -w "$P/matrix/zeros3.go"
    python "$C/sections109.py" "$P/matrix/zeros3.go" "$P/sections/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,walk105_test.go,scan109_test.go,sections109_test.go,opaque109_test.go} "$P/sections/"
    (cd "$P/sections" && gofmt -w zeros3.go && go test -c -o ../sections.test zeros3.go *_test.go)

Matrix selectors: MA109_RUN=1 (scalar), MA109_RUN=1 plus MA109_WORD=1 (word), MA109_VALUE=1 (cached index reads), MA109_OPAQUE=1 (opaque arithmetic). For the whole-walker matrix without opaque use the output of matrix109.py with scan109_test.go and common native/walk tests only. TestMA109WordOracle and TestMA109DebugBudget compare exact low-level controls, TestMA105GenericWalk and TestMA109OpaqueTrace compare native source/slot receipts. Include all eleven original DEXs.

    python "$C/run8109.py" "$P/base/zeros3.go" "$P/run8/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,walk105_test.go,run8_scan109_test.go} "$P/run8/"
    cp "$C"/{native100_test.go,sinks101_test.go,walk105_test.go,run8_scan109_test.go,base_sections109_test.go} "$P/base/"
    for v in base run8; do (cd "$P/$v" && gofmt -w zeros3.go && go test -c -o "../$v.test" zeros3.go *_test.go); done

Use MA100_MANAGED with the full original set from LR61 for compare96.py, and Loop/Calendar/KISS secondary/AntennaPod for five-process timings. Set GOGC=100, GOMAXPROCS=1, pin one allowed CPU. For the stage comparison use BenchmarkMA109Sections, -test.benchtime=10x; use BenchmarkMA109Walk and BenchmarkMA100NativeManaged for whole timings, -test.benchtime=3x. Run managed scoped historical tests and fidelity race subset on the static run8 candidate, plus go vet and standalone build.
