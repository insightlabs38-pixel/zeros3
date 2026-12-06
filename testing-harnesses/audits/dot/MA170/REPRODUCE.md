# Reproduce MA170

Go 1.27. Start with MA169 preview SHA-256
52b7ed9ca98d867bbb1da6cacfc861cd3316ffecf0c46669733703fbe0a7ec7f.
Apply patches/notification-preview.patch or regenerate with
code/gen.py BASE | gofmt and confirm the hash in TESTING.md.

Run code/fault_test.go with the MA169 test wrappers in a minimal module.
For regression, combine the preview and code/{fault,qualify,barrier}_test.go
with the same isolated full test tree as MA169, without extra wrappers.
    go test -race -v -count=1 -run 'TestMA170|TestFBJ2Grouped(Replay|DamageRefuses|Golden|SyncFailure)|TestDeleteObjects|TestMultipart_HappyPath' .

For benchmarks first apply LR106's sync-only instrumentation and gofmt.
Add code/{panel,offered}_test.go and the MA169 test wrappers. Execute
TestMA170NotifyPanel and TestMA170OfferedPanel separately on pinned
P2 and P4; modes 0/1/2 are baseline/parts/both in ambient; 3/4/5
are the same with 250 µs requested Sync delay. Closed loop is timed
from each goroutine's invocation; offered is timed from each pulse's
scheduled timestamp, with dispatch lag recorded separately.
Use code/summarize.py on the receipts. No network in the timing panel.
