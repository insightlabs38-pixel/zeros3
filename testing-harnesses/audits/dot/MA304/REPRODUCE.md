Base MA303 on closed DF47, raw zeros3.go SHA-256
bb50142568fd933920cb4107309293597f35a3d338545d58d2cbb707bead5ad5.
Apply patches/selected.patch for 45f1fc204c400b7c0aa796a0c8261c1aba7968424dc144f8b790c9e9986ea612.
Copy code/*_test.go (MA303 files are just shared measurement helpers).
Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2, GOGC=73, CPUs 5,6.
Temporary native test stores on ext4.

    go test -short -v -count=1 -run '^Test(MA304|ListObjectsV2_)' .
    go test -race -short -v -count=1 -run '^Test(MA304(ListObjectsXMLExact|UTF8EscapeCuts)|ListObjectsV2_)' .
    go vet zeros3.go
    go build zeros3.go

MA304 timing modes: 0 short keys, 1 long URL-form keys, 2 mixed objects and
common prefixes. Arm 0 and 2 stock, arm 1 fixed-schema. raw/compare.log is
the first preview, which lacks the final UTF-8 scratch cutoff cases.
