# Reproduce LR148

Base: MA226 source SHA-256
`88a1744cae3ea49d426101377a77da406b95649d202eec5db54da6d27dbceec0`.
Save code/lr148_trace_test.go.txt as the test file. Go 1.27, 2 pinned
CPUs, GOMAXPROCS=2, GOGC=73 and ext4 TMPDIR:
```sh
go test -v -count=1 -run '^TestLR148NativeTrace$' zeros3.go lr148_trace_test.go > trace.log
python3 code/replay.py trace.log --partition train > training.csv
python3 code/replay.py trace.log --partition holdout > holdout.csv
```
Trace generation checks the actual summary and walks the exact verified
native metadata tree. The simulator traces independently of the
retention in that verification. To reuse saved observations, combine
archive parts in numeric order, verify SHA256SUMS and unpack raw/.
No model changes were made after viewing the held-out replays.
