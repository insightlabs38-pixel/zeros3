Use exact MA291 on closed DF47, zeros3.go SHA-256 17d62665c87747549ef25e0625206d1cdc0f159ba59a39c7a4792a4919833744. Copy code/ma292_joints_test.go. Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2 on CPUs 3,4, GOGC=73, disposable local ext4.

    go test -v -count=1 -run '^TestMA292JointCompletionTradeoff$' zeros3.go ma292_joints_test.go
    go test -v -count=1 -run '^TestMA292FedJointCases$' zeros3.go ma292_joints_test.go

Stock exercises native complete, memoized probe adds an exact fixed-width key, sorted mode sorts a temporary vector (heads lexicographical and tails reverse-lexicographical) when both span and record thresholds pass. 0/3 are stock A/A, 1 memo, 2 sorted. The benchmark measures only terminal proof, not the record feeding or full pack retention operation. No format or engine delta. A single unused-variable build failure was corrected before any reported timing.
