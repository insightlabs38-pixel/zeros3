# MA106 reproduction

Start with the exact DF41-based audited source after LR61. Use Go 1.27.0 on Linux amd64, stdlib engine without added runtime deps. The 16 native originals and setting widths match LR61, including the November AntennaPod APK pinned there.

    C=/absolute/path/to/MA106/code
    P=$(mktemp -d)
    mkdir -p "$P"/{matrix,cursor,final}
    python "$C/emit106.py" /path/to/LR61-source.go "$P/matrix/zeros3.go" matrix
    python "$C/cursor106.py" "$P/matrix/zeros3.go" "$P/cursor/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,emit106_test.go,cursor106_test.go} "$P/cursor/"
    (cd "$P/cursor" && gofmt -w zeros3.go && go test -c -o ../cursor.test zeros3.go *_test.go)
    python "$C/final106.py" "$C/emit106.py" /path/to/LR61-source.go "$P/final/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,candidate_emit106_test.go} "$P/final/"
    (cd "$P/final" && gofmt -w zeros3.go && go test -c -o ../final.test zeros3.go *_test.go)

Set MA100_MANAGED to the authentic fixture glob for each native lane. The test mode selector MA106_MODE runs base, direct, reuse, reserve, cursor, joint, and all on the matrix binary. Neither selector nor cursor is in the final engine patch. Compare the final build to the actual prior LR61 executable, not only the wrapper matrix baseline. To check read and sink traces, run TestMA106PackShape and TestMA106NativeSinkContract on the Loop, Calendar, secondary KISS and AntennaPod emitters. The cursor experiment additionally runs TestMA106CursorExact with its randomized/restored-order controls.

Run TestMA100NativeManaged on every native original across six settings. Compare log receipts using compare96.py against LR61's original native log. For benchmark select the four native DEX files above, pin one allowed CPU, GOMAXPROCS=1/GOGC=100, -test.bench '^BenchmarkMA100NativeManaged/encode', -test.benchtime=3x, alternate old and new across 5 processes. Re-run managed scoped root tests, the two fidelity race suites, standalone vet and single-file build with candidate engine source.
