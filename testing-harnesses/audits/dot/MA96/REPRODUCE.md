# MA96 reproduction

Use Go 1.27.0, Linux/amd64. Retrieve closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 and confirm raw/build.txt. Obtain the LR54 physical corpus slices and MA92 / MA86 producer files from their reproduction recipes. MA96 fixture producer uses libsnappy.so.1, PyArrow 21.0.0 and NumPy 2.3.5. Verify raw/original.tsv, and use the MA86 go-snappy-1.sst, not an independent SST generator replacement.

    python code/make.py /path/to/LR54/corpus /tmp/ma96-assets > /tmp/ma96-input.tsv
    export MA96_ASSETS=/tmp/ma96-assets MA92_ASSETS=/tmp/ma92-assets MA86_ASSETS=/tmp/ma86-assets
    cp /path/to/code/*_test.go .
    tests="zeros3.go physical_test.go snappy_test.go signed_test.go sst96_test.go signed_large_test.go"
    go test -v -run '^TestMA96' $tests
    git apply --check /path/to/patches/qualified-df41.patch
    git apply /path/to/patches/qualified-df41.patch
    go test -v -run '^TestMA96' $tests
    go vet $tests
    go build -o zeros3-audit zeros3.go
    go test -race -v -run '^TestMA96(IndependentCRC|PhysicalProducers|SSTCrossPath|SignedLarge)$' $tests
    go test -run '^$' -fuzz '^FuzzMA96CanonicalFragments$' -fuzztime=20s $tests
    go test -c -o ma96.test $tests
    taskset -c <allowed-core> env GOMAXPROCS=1 GOGC=100 ./ma96.test -test.run '^$' -test.bench '^BenchmarkMA96(Bodies|Round)$' -test.benchmem -test.benchtime=60ms

For code generation call variants.py with baseline and output path, then tokens: nopad; nopad load extend; crc; direct; nopad load extend crc direct; nopad load extend crc direct share. Run gofmt on generated output. Use distinct disposable sources and alternate base/share/share/base/base/share on the same exclusive core. Summary columns are ratio:ns/op:B/op:allocs/op:independent processes. Abort comparison when the selected physical fingerprints differ. The predictor benchmarks use the same exact payloads and commands; native whole/range lanes measure end-to-end codec/reassembly, not signing or remote I/O. Race and fuzz are correctness lanes, not benchmark runs.
