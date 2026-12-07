# Reproduce MA245

Start at selected MA244 source `6228af222c37b22b30d73f20a76037020af687aec30802a681f93c9e947aad18`. Apply the lab-only patch with --fuzz=0 -p1 and copy .go.txt tests without .txt. Go 1.27, GOMAXPROCS=2, GOGC=73 and two pinned CPUs.
```sh
MA245_GIT_TREES="$tree_dir" go test -count=1 -v -run '^TestMA245LeafDecodeMatrix$' zeros3.go lr153_data_test.go ma245_suffix_test.go
```
Input trees are from MA228. Modes 0 and 4 are stock, 1 and 3 check suffix before ownership, 2 checks it after ownership. Valid native traversal, mutated decoder, and raw-buffer overwrite checks run together. Verify archive SHA256SUMS.
