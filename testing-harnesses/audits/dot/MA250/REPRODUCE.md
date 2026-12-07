# Reproduce MA250

Lab observes MA248 source `a96d0c3d7cd3ca0cfcb73a7132ce8d6c5468cc8346ee2ed7be2fb2d75929d02e`. Apply observe-lab.patch with patch --fuzz=0 -p1, copy ma250_identity_test.go without .txt and run `go test -v -count=1 -run '^TestMA250IdentityMatrix$' zeros3.go ma250_identity_test.go`.

For selected patch start at MA249 exact source `69d4b3ac640df493398be7b353c1f67ab52f1fa1114c7f2ce6cf1e48a920016d`, add the same test alongside DF46 root tests/testdata, and run the normal/race selectors identified by the top-level names in raw logs. The history compatibility tests invoke git show; give them read-only GIT_DIR pointing at a clone that contains `dfbbc8b95a25814840a124df0b88be3d1ad44008`, and set ZEROS3_BINCACHE to a scratch directory to share the exact old executable. Go 1.27, two pinned CPUs, GOMAXPROCS=2 and GOGC=73; use ext4 TMPDIR. Verify archive SHA256SUMS.
