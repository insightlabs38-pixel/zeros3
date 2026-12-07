Base raw zeros3.go SHA-256 034819f2c410dbee7e485faf9e515eff47ca91b65ef6fd6ffe0170563cad1a73.
Apply patches/native-policy-observer.patch only for this experiment, copy
code/ma312_slots_test.go. Go 1.27, GOMAXPROCS=2, ext4, CPUs 5,6.

    go test -v -count=1 -run '^TestMA312SlotEvidence$' zeros3.go ma312_slots_test.go

Regimes 0–4 in README order. Arm 0 incumbent, 1 object-name recurrence,
2 name/physical slot recurrence. Fixed 64-observation threshold, two
physical cache budgets, four same-length waves. Reported flags are eligible
policy calls, not actual burst dispatch counts.
