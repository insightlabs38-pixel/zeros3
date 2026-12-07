Use MA306 source raw SHA-256 034819f2c410dbee7e485faf9e515eff47ca91b65ef6fd6ffe0170563cad1a73.
Apply patches/native-policy-observer.patch (same underlying mechanism as MA310),
then copy code/ma311_confidence_test.go.

    go test -v -count=1 -run '^TestMA311RestartConfidence$' zeros3.go ma311_confidence_test.go

Go 1.27, GOMAXPROCS=2, ext4, CPUs 5,6. Arm 0 stock; arms 1/2 use fixed
16-repeated/16-hit and 24-repeated/8-hit gates across a 64-observation window.
Runtime hash evidence and gate are test-only. Cases 0–7 follow MA310;
8 skewed new bursts with old gaps; 9 recurring 1/8 overlap.
