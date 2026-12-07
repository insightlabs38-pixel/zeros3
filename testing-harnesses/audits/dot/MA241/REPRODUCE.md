# Reproduce MA241

Use [MA240](../MA240/REPRODUCE.md)'s exact packed preview source and all its four test dependencies. Add the two source files here with .txt removed. Recreate authentic Git-tree lists as in [MA228](../MA228/REPRODUCE.md). Go 1.27, GOGC=73, GOMAXPROCS=2, CPU affinity pinned to a pair. Use an ext4 TMPDIR (not tmpfs).
```sh
MA241_GIT_TREES="$tree_dir" go test -v -count=1 -run '^TestMA241PhysicalPlacement$' *.go
MA241_GIT_TREES="$tree_dir" go test -race -v -count=1 -run '^TestMA241PhysicalPlacement$' *.go
go test -v -count=1 -run '^TestMA241MappedExtents$' *.go
python3 code/compare.py placements.csv placement.log extents.log
```
Use placements.csv from LR153. Own authenticated test pages and unchanged native rows are verified. The ext4 metadata delta is an observation, not a cross-filesystem assertion. Evidence archive parts are SHA-256 indexed.
