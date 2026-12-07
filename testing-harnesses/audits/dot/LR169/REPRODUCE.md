Use the closed DF46 overlay through MA286, raw zeros3.go SHA-256 9d2f95c297e444f87f59cb5f3b7cc614bdf96370ff9bea401d21ea37b1e430db. Copy code/lr169_extent_test.go, Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOMAXPROCS=2 bound to CPUs 3,4, GOGC=73, local ext4.

    go test -v -count=1 -run '^TestLR169ExtentBudget$' zeros3.go lr169_extent_test.go

Raw field layout is as in MA287 with one extra arm (4 = the probe-budget fallback). Shapes 5/6 are early/late fragmentation. The data is generated, full SHA verified on each invocation, then scratch destroyed. No runtime candidate and no experiments on user stores.
