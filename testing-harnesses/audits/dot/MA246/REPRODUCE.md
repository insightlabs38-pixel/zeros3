# Reproduce MA246

Start from selected MA244 source `6228af222c37b22b30d73f20a76037020af687aec30802a681f93c9e947aad18`. Apply either patch independently with patch --fuzz=0 -p1. Use Go 1.27, GOMAXPROCS=2, GOGC=73, two pinned CPUs and ext4 TMPDIR.
```sh
git show 04e574d75f2e31a0f1464b2a0b60e07f5e52aa6a:zeros3.go > /tmp/ma246-df45.go
git show 1c8e7a66fac81a253369c3d376e054fe6765d228:zeros3.go > /tmp/ma246-df46.go
export MA246_BASE=/tmp/ma246-df45.go MA246_OTHER=/tmp/ma246-df46.go
go test -v -count=1 -run '^TestMA246ObjectDiffMatrix$' zeros3.go ma246_diff_test.go
```
The final command is for the lab patch. Rename .go.txt tests. For selected patch use the DF46 root tests/testdata and ma246_exact_test.go. Run `go test -v -count=1 -run '^(TestMA246SelectedObjectDiff|TestObjectDiff_.*|TestDF45ProducerIdentity)$'`, then repeat with -race omitting TestDF45ProducerIdentity. Run standalone build and file vet. Check raw SHA256SUMS.
