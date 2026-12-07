MA337 validated word-mask overlay source zeros3.go SHA-256 287fc8f536064721f1ebe63f7a6905558dc2d5a16dbfc05222e2b570d7387a53. Set Go 1.27, GOGC=73, GOMAXPROCS=2, ext4, taskset 5,6. Copy lr184_wire_test.go alongside zeros3.go.

    go test -v -count=1 -run '^TestLR184RowEnvelope$' zeros3.go lr184_wire_test.go
    go test -run '^$' -bench '^BenchmarkLR184Complete' -benchtime=80ms -count=4 zeros3.go lr184_wire_test.go
    go test -run '^$' -fuzz '^FuzzLR184BoundedRows$' -fuzztime=20s -parallel=2 zeros3.go lr184_wire_test.go

Bench arms -3 and -1 are stock JSON and same-stock A/A; -2 gzip-fast JSON with fresh state; -4 gzip-fast JSON with reused encoder state (encode only); 0 fixed binary records; 1 binary digests with varint lengths; 2 ordered dictionary; 3 dictionary plus runs. LR184 rows list fixture, row count, distinct count, codec, full JSON bytes, gzip bytes and complete raw binary envelope bytes. The separate LR184_BASE64 rows include JSON wrapping/base64 transport overhead. Native 8 MiB file inputs are deterministic synthetic random and repeated, scanned by the engine's actual CDC path.

Additional native source and repeat-distance checks:

    go test -v -count=1 -run '^TestLR184RealSource$' zeros3.go lr184_wire_test.go lr184_source_test.go
    go test -v -count=1 -run '^TestLR184OrderedRepeatDistance$' zeros3.go lr184_wire_test.go lr184_window_test.go

In a separate copy, apply patches/one-allocation-hex.patch to lr184_wire_test.go and rerun the exact test and `-bench '^BenchmarkLR184CompleteDecode/16384/' -benchtime=90ms -count=4` for fast-exact.log and fast-bench.log. Summarize with code/aggregate.py.
