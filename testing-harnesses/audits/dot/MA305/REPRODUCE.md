Base MA304 on closed DF47, zeros3.go SHA-256
45f1fc204c400b7c0aa796a0c8261c1aba7968424dc144f8b790c9e9986ea612.
Apply patches/switchable-observation.patch for this test only, copy
code/ma305_endpoint_test.go. Go 1.27, GOFLAGS='-p=1 -buildvcs=false',
GOMAXPROCS=2, GOGC=73, CPUs 5,6, ext4 temporary native stores.

    go test -short -v -count=1 -run '^TestMA305NativeList(Timing|LateFailure)$' .

Seven rotations times three arms, 11 requests per warm arm and four per
purged arm. MA305 rows are cell, cache regime, round, arm, repeat, ns,
process cumulative bytes allocated, and output bytes. Round medians compared
before taking median of ratios. Arm 1 selected XML; arms 0 and 2 stock.
