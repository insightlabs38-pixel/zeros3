Base MA308 raw zeros3.go SHA-256 501348cdf8066cb3670bdea01c2b04a512a22ffc4998aebab77f0535d11b0efb.
Apply patches/distance-threshold-preview.patch for the experiment only. Copy
code/ma316_filter_test.go into a root with closed DF47 testdata/p7.
Go 1.27 local ext4, GOMAXPROCS=1, GOGC=73, CPU 5.

    go test -v -count=1 -run '^TestMA316DistanceMinimum$' zeros3.go ma316_filter_test.go

Modes 0 random, 1 runtime source, 2 periodic, 3 Parquet, 4 SST, 5 mixed,
6/7 compiler binary positions, 8 engine source. Arm 0 and 2 stock, 1 light,
3 aggressive. Each row contains encoded bytes, encode ns, decode ns and
the encoded digest. Output bytes verified on every arm.
