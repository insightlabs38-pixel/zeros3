# MA44 reproduction

Linux/ext4 scratch, Go 1.27.0, GNU patch/tar, Python 3. Pin raw DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`, check raw/scope.sha256, and do not use the audit branch's historical source. Copy the audit code to empty scratch; take go.mod and zeros3.go from DF39 into variants/stock and overlay code/body_test.go. Run `go test -c -o stock.test` there, then from scratch capture stock TestMA44Exact and TestMA44Enumerate with `-test.v` into raw/stock-exact.log.

Set a private scratch TMPDIR and GOMAXPROCS=3. Run code/screen.sh and code/cursor-score.sh, then `python3 code/summarize.py raw screen` or `raw cursor`. Comparison lanes use deterministic valid body fixtures and source path parity, with the exit/reset conditions in the scripts. Benchmarks are sequential, not competing. Shape nominally 8,192 pieces tests metadata only; it does not materialize an actual 512 MiB object.

For complete reference proof use code/qualify.sh, or apply patches/complete-from-df39.patch to a disposable full DF39 tree with original test fixtures, overlay code/body_test.go, code/piece_cursor_test.go and code/signed_body_test.go there, and run the named commands. Do not apply the complete diff atop its modular pieces. The initial metadata screen's combined.patch does not add the later read cursor. Optional enum remains in the complete qualified reference composition but was not demonstrated useful by the OS-inclusive benchmark. All existing record/group race and integrity gates are unchanged.

Run code/final-score.sh after full qualification for the tighter one-P isolated measurements on large record serialization and paths. The signed scratch endpoints use test credentials and two clients, never an actual bucket.
