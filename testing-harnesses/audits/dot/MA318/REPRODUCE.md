Use MA313 raw zeros3.go SHA-256 e8a981fc1e68c6324ddc4e607abb10552a435ec7d039bbc88a99f46e458bc598.
Apply patches/shared-price-preview.patch only for A/B; copy either
code/first or code/confirmation, not both. Use closed DF47 testdata/p7.
Go 1.27, GOMAXPROCS=1, GOGC=73, CPU 5, Linux ext4.

    go test -v -count=1 -run '^TestMA318' zeros3.go ma318_stock_test.go ma318_test.go

Arms 0,2 stock; 1 shared slot and suffix tables; 3 only shared slot prefixes.
Confirmation records include process CPU ns after wall ns.
