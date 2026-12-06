# Reproduce MA177
Go 1.27, exact MA176 base SHA-256:
`6ac792a39350ad267c4da4f31698628e816e6fa304cb5b8ed5a138d9e382a192`.

Apply `patches/selected.patch` or run
`python3 code/gen.py BASE ../LR114/code/frags_test.go ../LR114/code/reuse_test.go | gofmt`.
Expected selected SHA-256:
`b1abc170cc85399d581c1c1fcfc0cf30cdafc334e3437341098ecb355115222d`.

Standalone local panel: add `code/panel_test.go` and `code/put_test.go` to a minimal module using the selected engine. Run `go test -v -run '^TestMA177PagedCatalogPanel$' -count=2` under pinned P2 and P4, with GOGC=73 and GOFLAGS="-p=1 -buildvcs=false".

Native suite: selected engine, original root Go tests and testdata, plus panel, signed and fresh-read tests. Do not add the standalone Put helper to the native suite since it already has that helper. See raw logs for native and race selections. Rebuild and vet the single-file engine independently.
