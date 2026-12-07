Base MA313 raw zeros3.go SHA-256 e8a981fc1e68c6324ddc4e607abb10552a435ec7d039bbc88a99f46e458bc598.
Apply patches/dirty-price-preview.patch for the experiment only, copy
code/*_test.go. Go 1.27, GOMAXPROCS=1, GOGC=73, CPU 5, ext4, DF47 testdata/p7.

    go test -v -count=1 -run '^TestMA319' zeros3.go ma319_stock_test.go ma319_test.go

Arms 0,2 stock (original emitter and refresh); 1 marks changed groups.
MA319C records counts before each refresh; time rows include process CPU
and exclude the separate complete-price witness.
