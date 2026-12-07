Applied to the MA281 chain on closed DF46 1c8e7a66fac81a253369c3d376e054fe6765d228. Base and selected source SHA-256 are recorded in raw/source-sha256.txt. Apply patches/selected.patch in a clean directory with that base source; copy both code/*_test.go. stock_ma283_test.go is the frozen baseline helper from the pinned source, renamed only to share the test executable without altering the tested HTTP path.

Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2 bound to CPUs 5,6, GOGC=73, local ext4 scratch. Benchmark exact patched source and hash/length/trailer responses:

    go test -v -count=1 -run '^TestMA283' zeros3.go ma283_verify_test.go stock_ma283_test.go
    python code/summarize.py raw/diff-bench.log

Native proof uses signed HTTP requests to a disposable loopback service. Only valid fixture responses enter timing. Differential vector covers raw and bundle lengths around the 1 MiB bound, a maximal-length trailer, an oversized trailer rejected identically, a missing requested pack, hash rejection, and truncated-first-attempt retry. A second test verifies suffix bytes and full hashes over 7 window sizes, 8 input splitting patterns and 31 steps. For existing managed backup/offload integration, copy these tests into the pinned repo test overlay and run:

    go test -short -v -count=1 -run '^Test(MA283|DF38ManagedBackup|DF40ManagedBackup|DF22.*(Offload|Bundle|Recall))' .
    go test -race -short -v -count=1 -run '^Test(MA283|DF38ManagedBackup|DF40ManagedBackup|DF22.*(Offload|Bundle|Recall))' .
    go vet zeros3.go
    go build zeros3.go

Measured output and qualification receipts remain under raw/. No simulated cloud bandwidth extrapolation.
