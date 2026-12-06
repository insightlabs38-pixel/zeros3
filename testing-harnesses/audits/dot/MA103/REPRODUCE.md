# MA103 reproduction
Use immutable DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 and the tested MA100, MA101, LR59 and MA102 stack in order. Use Go 1.27.0 Linux amd64 and the five immutable repository binaries plus six independently acquired binary files in the MA100 and LR59 reproduction notes. Use a disposable directory.
 
    C=/absolute/path/to/MA103/code
    python "$C/opcode.py" baseline.go opcode.go
    python "$C/masksort.py" opcode.go zeros3.go
    gofmt -w zeros3.go
    cp "$C"/*_test.go .
    export MA100_MANAGED='/fixtures/dex/*.dex:/fixtures/clr/*.dll:/release/*.dex:/release/*.dll'
    go test -v -run '^Test(MA100NativeManaged|MA103)' zeros3.go *_test.go
    go test -c -o ma103.test zeros3.go *_test.go
    taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 ./ma103.test -test.run '^$' -test.bench '^BenchmarkMA103(NativeInsns|WindowSetup|CompareWalkers)$' -test.benchmem -test.benchtime=75ms
 
Run three alternating independent processes. The separate variants.py generator uses flag reserve for the pre-sized materialized walk, or no flag for growth. Do not stack it into the measured default. Compare final-ordered-native-receipts.tsv with stdout excluding Go test source line numbers. wire-proof.py compares all native full-encode receipts with LR59/raw/native-wire.tsv. The original root historical fixtures must be present for the managed lifetime/frozen-wire tests.
