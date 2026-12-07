Base raw zeros3.go SHA-256 10dda2d5ddaed502b6ce1455fcefaca7294b739dc6b7636ec9f6e62ec38637d4 (MA300 on closed DF47).
Go 1.27, full root tests and testdata at closed DF47; local ext4 for temporary stores.
Apply patches/observation-only.patch for this test only, copy code/ma301_span_test.go to root.

    go test -v -count=1 -run '^TestMA301NativeMultipartSpanGeometry$' . >span.log
    python3 /path/to/MA301/code/replay_ring.py span.log >ring.tsv

The saved span.log is partitioned under raw/span.log.part-* in lexical order.
Replay deducts no native hash work and credits only an exact verified source
range where the unchanged native matching cursor reports success.
