Base: selected MA296 on closed DF47, zeros3.go SHA-256 2437f6fe4c4af0fa127c5fdbd07dbffa8f799b6502a2cce57d9e621a34d46b86. Apply patches/scratch-preview.patch for exact candidate 1dd5f3d9056106b5daeb7b66e0b98c92c59045532c56e034858ddf8f21db87d9. Copy code/*_test.go. Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2, GOGC=73 and local ext4. Local parse on CPUs 0,1; signed multi-page on CPUs 3,4.

    go test -v -count=1 -run '^TestMA297' zeros3.go ma295_list_test.go ma297_scratch_test.go ma297_stock_test.go ma297_wire_test.go

Arms 0/2 are unchanged, 1 uses scratch. Signed mock GETs, no real bucket. Fixtures compare cleared fields after failed transport, XML failures and valid pages, then check actual HTTP count and accumulator sums. The full integration gate is not claimed because this is a nonselected preview.
