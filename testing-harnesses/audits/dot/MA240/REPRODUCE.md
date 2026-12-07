# Reproduce MA240

Use the exact packed preview [MA238](../MA238/REPRODUCE.md), not selected ordinary MA239. Copy lr150_pack_test.go, lr150_fixtures_test.go, ma231_cutover_test.go from the named batches and code/ma240_reader_test.go.txt without .txt. Recreate the Git path/blob lists via [MA228](../MA228/REPRODUCE.md).
```sh
MA240_GIT_TREES="$tree_dir" go test -v -count=1 -run '^TestMA240PackedRequestRead$' zeros3.go lr150_pack_test.go lr150_fixtures_test.go ma231_cutover_test.go ma240_reader_test.go
```
Run again with -race. Go 1.27, GOMAXPROCS=2, GOGC=73, two pinned CPUs and ext4 TMPDIR. Times are specific to this environment. Check ordered raw archive parts with SHA256SUMS.
