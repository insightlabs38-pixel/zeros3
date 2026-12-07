# Reproduce LR159

Use exact MA251 source `645dc0e172ad7036c4a85787b947d13dba2b086e8cf7dd43e01129bb42375114` for the reader and codec. Recover independent dev/holdout cache inputs by using [MA256](../MA256/REPRODUCE.md)'s stock seed procedure. The final measurements use those exact two new seed directories; older duplicate data appears only in a contrast receipt.
```sh
LR159_A="$dev_seed/plan-cache" LR159_B="$holdout_seed/plan-cache" go test -v -count=1 -run '^TestLR159AdaptiveStoredPlanFrames$' zeros3.go lr159_stored_test.go
```
Use Go 1.27, GOMAXPROCS=2, GOGC=73, two CPUs and ext4 TMPDIR. Rename .go.txt source when copying. Modes 0/3 are stock; 1 stores ≤512 bytes; 2 stores one-block candidates. Timing excludes writes, fsync and stat. Check archive SHA-256.
