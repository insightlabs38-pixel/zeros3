Use zeros3.go SHA-256 db23e529809bddab2563d7bbe4584acd71f9b13bae19941f8a256623d87630f4 (MA323); copy the Go test into the same directory. Go 1.27, GOMAXPROCS=4, GOGC=73, ext4 TMPDIR. Restrict both arms to the same CPUs.

    go test -v -count=1 -run '^TestLR180NegotiationWaves$' zeros3.go lr180_waves_test.go
    go test -race -v -count=1 -run '^TestLR180NegotiationWaves$' zeros3.go lr180_waves_test.go

Rows after LR180 are descriptors/request, injected milliseconds, round, arm, wall ns, process CPU ns and successful request count. Arms 0/2 stock, 1 width two, 3 width four. Median each arm, then divide by arm 0 for ratios. No external endpoint or credentials required.
