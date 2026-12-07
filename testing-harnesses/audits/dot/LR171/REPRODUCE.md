Base source: selected MA291 on DF47, exact SHA-256 17d62665c87747549ef25e0625206d1cdc0f159ba59a39c7a4792a4919833744. Copy code/lr171_bit_union_test.go. Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2 on CPUs 3,4, GOGC=73, local ext4 scratch.

    go test -v -count=1 -run '^TestLR171ExactIntervalUnion$' zeros3.go lr171_bit_union_test.go

Shape 0 contiguous all offsets, 1 spaced offsets, 2 repeated random positions, 3 disjoint aligned windows. Stock A/A are arms 0 and 3; 1 is word bitmap; 2 is difference-counter array. Measure the retained native representation, comparing exact sets outside timed loops. Verify exact missing counts in all iterations. This is an independent union kernel, not a proof of native file throughput or a replacement for the exact word matcher.
