# LR62 reproduction

Use Go 1.27.0 and the measured DF41 base through MA107's cached-strings patch. The native release sources are those in MA100/LR59/LR60/LR61. Capture one temporary spool per original DEX or CLR binary in auto-12; tapes are generated privately, not committed. A tape record is little-endian u64 position, byte stream, byte class, little-endian u32 payload length, then native payload. The corpus manifest records its exact hash.

    C=/absolute/path/to/LR62/code
    P=$(mktemp -d)
    mkdir -p "$P"/{observe,matrix,typed,final,tapes,block}
    python "$C/observe62.py" /path/to/MA107-source.go "$P/observe/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,capture62_test.go} "$P/observe/"
    export MA100_MANAGED='/pinned/fixtures/*.dex:/pinned/releases/*.dex:/pinned/fixtures/*.dll:/pinned/releases/*.dll'
    (cd "$P/observe" && LR62_TAPES="$P/tapes" go test -v -run '^TestLR62CaptureSpool$' zeros3.go *_test.go)
    python "$C/block62.py" "$P/tapes"

Generate matrix, typed, and clean candidate source:

    python "$C/integrate62.py" /path/to/MA107-source.go "$C/spool62.go.inc" "$P/matrix/zeros3.go"
    gofmt -w "$P/matrix/zeros3.go"
    python "$C/typed62.py" "$P/matrix/zeros3.go" "$P/typed/zeros3.go"
    python "$C/final62.py" /path/to/MA107-source.go "$C/final62.go.inc" "$P/final/zeros3.go"
    cp "$C"/{native100_test.go,sinks101_test.go,candidate_spool62_test.go} "$P/final/"
    (cd "$P/final" && gofmt -w zeros3.go && go test -c -o ../final.test zeros3.go *_test.go)
    LR62_TAPES="$P/tapes/*.tape" "$P/final.test" -test.v -test.run '^Test(LR62(NativeSpools|SpoolContract)|MA100NativeManaged)$'

For the legacy and extra layouts use spool62_test.go alongside the generated engine source; add "typed-fast" to lr62Modes only for the typed source. Run the self-contained block research program separately via go test -c block62_test.go. Use exact LR62NativeSpool or LR62Blocks benchmarks with the Loop, Calendar, AntennaPod and Newtonsoft tapes, GOMAXPROCS=1, GOGC=100, one core, -test.benchtime=2x, five fresh processes. Capture and validate exact full native wire with compare96.py. Run scoped managed root, race-enabled fidelity, go vet and single-file build on final source.
