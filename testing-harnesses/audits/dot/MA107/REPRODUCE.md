# MA107 reproduction

Use Go 1.27.0 Linux amd64 and the exact closed DF41-based audited source through MA106. Set MA100_MANAGED to the same Loop, Calendar, KISS secondary and AntennaPod 3.13.0 files for pricing; use the full 16-file native corpus for the wire oracle.

    C=/absolute/path/to/MA107/code
    P=$(mktemp -d)
    mkdir -p "$P"/{profile,base,one,loop,word,fixed,span,final}
    cp /path/to/MA106-source.go "$P/base/zeros3.go"
    python "$C/profile107.py" "$P/base/zeros3.go" "$P/profile/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,profile107_test.go} "$P/profile/"
    (cd "$P/profile" && go test -v -run '^TestMA107NativeWidthProfile$' zeros3.go *_test.go)
    for v in one loop word; do python "$C/variants107.py" "$P/base/zeros3.go" "$P/$v/zeros3.go" "$v"; done
    python "$C/fixed107.py" "$P/base/zeros3.go" "$P/fixed/zeros3.go"
    python "$C/span107.py" "$P/base/zeros3.go" "$P/span/zeros3.go"
    python "$C/final107.py" "$C/variants107.py" "$C/fixed107.py" "$P/base/zeros3.go" "$P/final/zeros3.go"
    for v in base one loop word fixed span final; do
      cp "$C"/{native100_test.go,sinks101_test.go,leb107_test.go,walk105_test.go} "$P/$v/"
      (cd "$P/$v" && gofmt -w zeros3.go && go test -c -o "../$v.test" zeros3.go *_test.go)
    done
    "$P/final.test" -test.v -test.run '^Test(MA107LEBInputs|MA105GenericWalk|MA100NativeManaged)$'

Normalize original and candidate cursor and generic receipts by removing source line prefixes. Compare native output receipt files using compare96.py; comparison requires genuine matching case count. To rerun timings alternate base/final across five processes, GOMAXPROCS=1 and GOGC=100, taskset one allowed logical CPU, -test.bench '^Benchmark(MA107Walk|MA100NativeManaged)' and -test.benchtime=3x. The matrix controls are independent standalones applied to the same baseline, not successive patches.

The preferred string-only candidate starts from the same MA106 source, not the integer-and-fixed control:

    mkdir -p "$P/string"
    python "$C/string107.py" "$P/base/zeros3.go" "$P/string/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,leb107_test.go,walk105_test.go,string107_test.go} "$P/string/"
    cp "$C/string107_test.go" "$P/base/"
    for v in base string; do
      (cd "$P/$v" && gofmt -w zeros3.go && go test -c -o "../$v-string.test" zeros3.go *_test.go)
      "$P/$v-string.test" -test.v -test.run '^Test(MA107StringRuns|MA105GenericWalk|MA100NativeManaged)$'
    done

Confirm with the four release inputs and original native walker plus whole encode and decode benchmark. Re-run scoped historical managed, fidelity race, standalone vet and executable build on the string-only source.
