# Reproduce MA228

Start from MA226 scratch source
`88a1744cae3ea49d426101377a77da406b95649d202eec5db54da6d27dbceec0`;
MA227 does not touch cache admission. Apply
[hash-rank-preview.patch](patches/hash-rank-preview.patch) with zero
fuzz. This is a lab patch with counters/switch and is not selected.
Go 1.27, GOMAXPROCS=2, GOGC=73, two pinned CPUs, ext4 TMPDIR. Save
code/*.go.txt as real test files adjacent to zeros3.go.

```sh
go test -v -count=1 -run '^TestMA228NativeRank$' zeros3.go ma228_rank_test.go
# From a read-only Git checkout containing the recorded closed commits:
while read -r ref; do git ls-tree -rz "$ref" > "$tree_dir/$ref.tree"; done < refs.txt
cp refs.txt "$tree_dir"
(cd "$tree_dir" && sha256sum -c /path/to/code/SHA256SUMS)
MA228_GIT_TREES="$tree_dir" go test -v -count=1 -run '^TestMA228GitCatalog$' zeros3.go ma228_git_test.go
```
Modes 0 and 2 are stock; mode 1 is hash rank. The Git holdout is
not a throughput run on its actual payload. No full suite or race
promotion was needed for this no-change decision.
