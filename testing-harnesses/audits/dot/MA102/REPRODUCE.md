# MA102 reproduction
Use DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427, apply measured MA100, MA101-after-MA100 and LR59-after-MA101 patches in order. Use immutable fixtures listed in MA100 and LR59. The candidate generator applies only to that stack. Go 1.27.0 Linux amd64.
 
    C=/absolute/path/to/MA102/code
    python "$C/variants.py" baseline.go zeros3.go order geom memwin
    gofmt -w zeros3.go
    cp "$C"/*_test.go .
    export MA100_MANAGED='/fixtures/dex/*.dex:/fixtures/clr/*.dll:/release/*.dex:/release/*.dll'
    go test -v -run '^Test(MA100NativeManaged|MA102(CheckedOrder|Geometry|NativeStages))$' zeros3.go *_test.go
    go test -c -o ma102.test zeros3.go *_test.go
    taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 ./ma102.test -test.run '^$' -test.bench '^BenchmarkMA102(Parse|SemanticTables)$' -test.benchmem -test.benchtime=70ms
    taskset -c <same-allowed-cpu> env GOMAXPROCS=1 GOGC=100 ./ma102.test -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$/^encode$' -test.benchmem -test.benchtime=90ms
 
Use independent processes and identical CPU pin. Candidate-only order test calls the new checked constructor; leave it out of a baseline build. Retain original test files and fixture directories for the existing root suite and race. Validate hashes with wire-proof.py <LR59/raw/native-wire.tsv> <test stdout>. Alternative flags in variants.py: hash for fixed canonical buffers (not in the qualified composition), geom for geometry sizing only, and memwin for the in-memory window alone.
