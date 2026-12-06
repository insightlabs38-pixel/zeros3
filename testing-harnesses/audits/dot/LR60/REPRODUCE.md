# LR60 reproduction
Use Go 1.27.0 Linux amd64. Start with DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 from a disposable copy and apply measured MA100, MA101, LR59, MA102 and MA103 patches in order. LR60 changes no runtime source in the repository. Use the eleven inputs pinned in MA100 and LR59, and ZIP-extract only the listed DEX members from the adjacent app packages below. Check every hash in raw/adjacent-sha256.txt; never execute the programs.
 
- Loop 2.3.1 release: https://f-droid.org/repo/org.isoron.uhabits_20301.apk, classes.dex.
- KISS Launcher 3.28.1 release: https://f-droid.org/repo/fr.neamar.kiss_228.apk, classes.dex and classes2.dex.
- Fossify Calendar 1.12.0 release: https://f-droid.org/repo/org.fossify.calendar_23.apk, classes.dex.
 
    C=/absolute/path/to/LR60/code
    python "$C/observe.py" baseline.go zeros3.go
    gofmt -w zeros3.go
    cp "$C"/*_test.go .
    export MA100_MANAGED='/fixture/*.dex:/fixture/*.dll:/releases/*.dex:/releases/*.dll'
    export LR60_CORPUS=/tmp/lr60-native
    mkdir -p "$LR60_CORPUS"
    go test -v -run '^TestLR60Capture$' zeros3.go *_test.go
    go test -v -run '^TestLR60(NativePrice|NativePreset|BundledPricing|AdjacentRetention|StickyReuse|CodecControls)$' zeros3.go *_test.go
    go test -race -run '^TestLR60CodecControls$' zeros3.go *_test.go
    go test -run '^$' -fuzz '^FuzzLR60CodecRoundTrip$' -parallel 2 -fuzztime=18s zeros3.go *_test.go
    go test -c -o replay.test zeros3.go *_test.go
    taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 ./replay.test -test.run '^$' -test.bench '^BenchmarkLR60RealReplay$' -test.benchmem -test.benchtime=70ms
 
Keep input basenames as those in raw/capture.tsv and raw/adjacent-capture.tsv. Tapes, release APKs, encoded binaries and compiled benchmarks are not committed. Run the corpus-builder once. Independent process medians use three repetitions. Candidate framing is experimental and not accepted by native on-disk readers; the harness verifies every reconstructed native group before feeding it to unchanged codec replay.
