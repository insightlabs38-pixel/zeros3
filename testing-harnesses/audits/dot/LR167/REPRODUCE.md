Use closed DF46 (git 1c8e7a66fac81a253369c3d376e054fe6765d228) with the selected chain ending at MA281 (zeros3.go SHA-256 83305bb7cc42ff0e1e3d17320d6071176224082ac4e7dd3e8ad949632fa3621b). Copy code/lr167_lookup_test.go beside it. Go 1.27, ext4 scratch, GOMAXPROCS=2 on CPU pair 5,6, GOGC=73, GOFLAGS='-p=1 -buildvcs=false'. Run:

    go test -count=1 -v -run '^TestLR167ExactPredictionTradeoff$' zeros3.go lr167_lookup_test.go
    LR167_CONFIRM=1 go test -count=1 -v -run '^TestLR167ExactPredictionTradeoff$' zeros3.go lr167_lookup_test.go

Modes: 0/4 same native baseline; 1 fixed 16 slots; 2 fixed 32 slots; 3 exact admission with fixed 16 slots and early gate. Lanes 0–6 respectively: distinct hit, distinct miss, eight repeated hits, late repetition after distinct misses, mixed repetition from start, six repeated misses, alternating repeated and distinct present keys. The second corpus deliberately changes keys, sealed-index history, and collision patterns. No data traffic, I/O or fsync during timing; this measures the locator probe only. The whole fixture is disposable. Run code/summarize.py against raw/discovery.log and raw/confirmation.log to reproduce the table metrics.
