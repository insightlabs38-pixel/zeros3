# LR59 reproduction
 
Use DF41 `0b19341d42fc7d41d35b5f1b88e9794040a7d427`, zeros3.go SHA-256 `7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187`. Replay the measured MA100 then MA101 stacked patches in a disposable copy. This is the measured baseline. The LR59 pristine apply check does not compare unstacked performance. Use Go 1.27.0 Linux amd64.
 
Retain the eight original MA100 files and read only `classes.dex` / `classes2.dex` ZIP members from the two additional Android archives. Do not run either archive. [KISS Launcher 3.29.0](https://f-droid.org/packages/fr.neamar.kiss/) (archive `https://f-droid.org/repo/fr.neamar.kiss_229.apk`) contains two files; [Fossify Calendar 1.12.1](https://f-droid.org/packages/org.fossify.calendar/) (archive `https://f-droid.org/repo/org.fossify.calendar_24.apk`) contains one. Match raw release hashes.
 
    C=/absolute/path/to/LR59/code
    python "$C/variants.py" baseline.go zeros3.go hash section fixed
    gofmt -w zeros3.go
    cp "$C"/*_test.go .
    export MA100_MANAGED='/fixtures/dex/*.dex:/fixtures/clr/*.dll:/release/*.dex:/release/*.dll'
    go test -v -run '^Test(LR59|MA100NativeManaged)' zeros3.go *_test.go
    go test -race -v -run '^TestLR59(NativeReadTrace|IdenticalReaderBoundaries|GroupingIsNotGenericReplacement)$' zeros3.go *_test.go
    go test -c -o identity.test zeros3.go *_test.go
    taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 ./identity.test -test.run '^$' -test.bench '^BenchmarkLR59(OffsetConstruction|HashKernel)$' -test.benchmem -test.benchtime=80ms
 
Generate independent hash-only and section-only source via flag names. Whole encode is BenchmarkMA100NativeManaged. Use three alternating independent processes and separate file/byte modes. Code in the checkpoint and close directories is part of the same LR59 branch folder. `native-prove.py` verifies ordered component hashes against the published 48 MA100 certificates plus 18 baseline output settings for the new releases.
