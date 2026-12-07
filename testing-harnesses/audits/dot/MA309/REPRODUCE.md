MA306 base raw SHA-256 034819f2c410dbee7e485faf9e515eff47ca91b65ef6fd6ffe0170563cad1a73.
Apply patches/restart-policy-preview.patch for the A/B only. Copy
code/ma309_restart_test.go. Go 1.27, GOMAXPROCS=2, local ext4, CPUs 5,6.

    go test -v -count=1 -run '^TestMA309RestartPhasePolicy$' zeros3.go ma309_restart_test.go

Each arm primes 380/1,430 one-page objects in an 8/32 MiB cache with normal
writes, closes and reopens the cache, and runs four equal-length phases.
Arm 0 incumbent, 1 untracked priority, 2 priority only for untracked bytes
above half the budget. Case order matches README.md. All exact hit checks
and physical-file survivor counts are independent of elapsed time; no
policy overhead or future workload is inferred from reuse counts.
