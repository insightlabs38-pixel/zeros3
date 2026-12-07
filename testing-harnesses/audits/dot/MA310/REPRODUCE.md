Base raw zeros3.go SHA-256 034819f2c410dbee7e485faf9e515eff47ca91b65ef6fd6ffe0170563cad1a73.
Apply patches/mock-second-miss-policy.patch only for this experiment. Copy
code/ma310_reuse_test.go. Go 1.27, GOMAXPROCS=2, ext4, CPUs 5,6.

    go test -v -count=1 -run '^TestMA310RestartSecondMiss$' zeros3.go ma310_reuse_test.go

Arms 0 stock, 1 inherited-first on a previously seen miss, 2 same evidence
with at most eight inherited removals in the pre-pass. Cases 0–5 identical
request geometry to MA309; 6 one-shot scan with duplicate every eighth
interval before old returns; 7 recurrent working set twice the initial
size. Probe key hashes approximate recent evidence, not authority.
