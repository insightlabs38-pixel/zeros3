Use MA308 base raw zeros3.go SHA-256 501348cdf8066cb3670bdea01c2b04a512a22ffc4998aebab77f0535d11b0efb.
Apply patches/group-price-preview.patch for the test only and copy code/*_test.go.
Go 1.27, GOMAXPROCS=1, GOGC=73, CPU 5, ext4; use closed DF47 testdata/p7.

    go test -v -count=1 -run '^TestMA315PriceEdges$' zeros3.go ma315_stock_test.go ma315_prices_test.go

0 and 2 stock, 1 grouped by length state, 3 narrow filled states.
MA315C counters are the existing all-state prices and actually required
length-state count before any variant. Bench timing includes full encode.
