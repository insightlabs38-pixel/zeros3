Use MA336 source SHA-256 864fb4be1977c7fdc7cf70ac6a5f4bffd134faaa2f547997077b83f0b2fdd849 and apply preview-source-count.patch. Prototype raw SHA-256 133daf2ddb6ac699758d386c52f6338a446911003a145c08faa0d137cde492d0. The preview adds only experimental count provenance to the existing projection. No production write path is changed. Go 1.27, GOMAXPROCS=2, GOGC=73, local ext4, P2, affinity CPUs 5,6 for timing.

    go test -v -count=1 -run '^TestLR183ProjectedSourceTradeoff$' zeros3.go lr183_source_projection_test.go
    go test -short -race -v -count=1 -run '^TestLR183ProjectedSourceTradeoff$' zeros3.go lr183_source_projection_test.go

Rows after LR183: rows/object, changed metadata objects, fixed service delay ms, round, arm (0/2 full source, 1 summary-first), wall ns, process CPU ns and response body bytes. A namespace baseline verifies existing incremental scope selection separately. No real WAN, transfer or publication is timed.

Use `-short` without `-race` for the smaller measured window (8×128).
Then run `python3 code/aggregate.py raw` to reproduce the paired medians.
