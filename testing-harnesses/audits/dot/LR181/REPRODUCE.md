Use zeros3.go SHA-256 e086fe9ddd2155ae21de4d8dcdf08d0d39fd80fa5620e217145f04d1cbf27539 (MA329). Copy Go files into the same directory. Go 1.27, P2, GOGC=73, taskset CPUs 5,6, ext4 TMPDIR. No external service.

    go test -v -count=1 -run '^TestLR181OrdinalExact$' zeros3.go lr181_ordinal_test.go
    go test -race -v -count=1 -run '^TestLR181OrdinalExact$' zeros3.go lr181_ordinal_test.go
    go test -run '^$' -bench '^BenchmarkLR181Ordinal$' -benchtime=45ms -count=5 zeros3.go lr181_ordinal_test.go
    go test -v -count=1 -run '^TestLR181GeometryFallback$' zeros3.go lr181_ordinal_test.go lr181_geometry_test.go
    go test -v -run '^$' -bench '^BenchmarkLR181Geometry$' -benchtime=70ms -count=4 zeros3.go lr181_ordinal_test.go lr181_geometry_test.go

To aggregate the initial run, concatenate raw/bench.log.part-* in natural order as raw/bench.log and verify its SHA-256 recorded in raw/bench.joined.sha256. Then run `python3 code/aggregate.py raw`. The zero-fallback baseline does not use the compact table. Random process seeds and placement variation are intentional; generated descriptors are deterministic.
