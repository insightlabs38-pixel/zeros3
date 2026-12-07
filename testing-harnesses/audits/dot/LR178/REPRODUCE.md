Use MA308 raw zeros3.go SHA-256 501348cdf8066cb3670bdea01c2b04a512a22ffc4998aebab77f0535d11b0efb.
Go 1.27 distribution provides exact toolchain fixtures; Parquet/LZ4 SST
from closed DF47 testdata/p7. Copy code/*_test.go into a root with testdata.

    go test -v -count=1 -run '^TestLR178LZRCOperationMix$' zeros3.go lr178_stock_test.go lr178_geometry_test.go

Logs contain original byte count, encoded byte count, original SHA-256,
direct calls/bits, tree calls/bits, reverse calls/bits, literal count,
short-repeat count, match count and copied bytes. Arithmetic counters
are a renamed native decoder copy with no production changes.
