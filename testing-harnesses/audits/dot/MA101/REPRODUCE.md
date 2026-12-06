# MA101 reproduction
Pinned closed DF41 `0b19341d42fc7d41d35b5f1b88e9794040a7d427`, source hash `7b464621801bde48a875cbedd8e56d2fe360dfdb2b0c08487fbe05968cc70187`. Go 1.27.0 Linux amd64. See MA100/REPRODUCE.md for the five repository and three public release binaries. Do not run them. Use two disposable base sources: pristine DF41 and optional DF41 with MA100 patches/measured-df41.patch applied.
 
    S=/absolute/path/to/MA101
    python "$S/code/variants.py" base.go zeros3.go linear sortscratch typedsort dexout clrout
    gofmt -w zeros3.go
    cp "$S"/code/*_test.go .
    export MA100_MANAGED='/df41/testing-harnesses/z3/dexz3/testdata/*.dex:/df41/testing-harnesses/z3/clrz3/testdata/*.dll:/holdout/*.dex:/holdout/*.dll'
    go test -v -run '^TestMA(100NativeManaged|101)' zeros3.go *_test.go
    go test -c -o native.test zeros3.go *_test.go
    taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 ./native.test -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$' -test.benchtime=75ms -test.benchmem
    python "$S/code/isolate-spool.py" zeros3.go selected.go
    go test -v -race selected.go spool101_test.go
    go test -c -o spool.test selected.go spool101_test.go
    taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 ./spool.test -test.run '^$' -test.bench '^BenchmarkMA101Spools$' -test.benchtime=70ms -test.benchmem
 
Keep the alternative source and the two isolated paths separate. Run the pinned historical root tests for TestRepZ4Managed and TestRepManaged; require existing native fixture data. Use native-check.py against the MA100 baseline's raw/native-wire.tsv. The test logs contain ordered component digests; no fixture binaries need to be committed.
