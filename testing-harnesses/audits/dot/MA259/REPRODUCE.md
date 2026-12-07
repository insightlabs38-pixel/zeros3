# Reproduce MA259

Apply replacement-lab.patch independently to selected MA252 `07a02e3744092941709c82ac6d7e7488b8a4aec4b9969c5e0e817d497f1bcb0e`. Rename the test from .go.txt. Use Go 1.27 and an ext4 TMPDIR so the one-block control measures actual allocation. Tests operate solely on generated disposable cache files.
```sh
go test -v -count=1 -run '^TestMA259(NormalCacheReplacement|CorruptSpaceCost)$' zeros3.go ma259_replacement_test.go
```
Verify SHA256SUMS before unpacking raw receipts.
