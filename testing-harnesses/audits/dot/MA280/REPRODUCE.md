# Reproduce MA280

Use selected MA276 source SHA-256 `7a814bf38b7d166fe128b638699cce9319b21a8a073cc3a70df36ec8e1b564e0`, with no modifications. Go 1.27 on Linux amd64, GOMAXPROCS=1, GOGC=73, one pinned CPU and ext4 TMPDIR. Run `go test -v -count=1 -run '^TestMA280ScatterVsOwnedContiguous$' zeros3.go ma280_vector_test.go` twice on different pinned cores. Mode 1 vector; 0/2 contiguous A/A. Round 0 forces small submissions and is excluded from timing summary; its exactness checks still run. All scratch offsets are below 4 GiB, not a portable raw syscall interface. Not for existing stores.
