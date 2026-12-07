# Reproduce LR156

Use [MA246](../MA246/REPRODUCE.md)'s lab patch and the same closed source pair exported into MA246_BASE and MA246_OTHER. Copy tests as .go, not .go.txt. Go 1.27, two pinned CPUs, GOGC=73, GOMAXPROCS=2.
```sh
go test -v -count=1 -run '^TestLR156ExactSparseIntersections$' zeros3.go ma246_diff_test.go lr156_intersection_test.go
```
Modes 0/3 are stock, 1 lexical positional sort, 2 numeric prefix sort plus exact refinement. Printed total allocations and timings include per-call construction, not corpus acquisition. Raw outputs are archived with SHA-256 checksums.
