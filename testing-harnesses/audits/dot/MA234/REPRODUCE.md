# Reproduce MA234

Base MA229 `174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
Apply mixed-reader-preview.patch in scratch with zero fuzz. Add
confirmed LR150 fixtures and pack code, MA231 cutover code and
MA234's test from code. Use Go 1.27, two pinned CPUs, GOMAXPROCS=2,
GOGC=73 and ext4 TMPDIR.
```sh
go test -race -v -count=1 -run '^TestMA234NativeMixedPages$' zeros3.go \
  lr150_fixtures_test.go lr150_pack_test.go ma231_cutover_test.go ma234_native_test.go
```
The negative ordinary missing-pack input exists only in scratch.
The first build receipt lacked the standalone test's PUT helper
and is excluded; exact production ingest/commit dispatch is used
in the working test. No external store is modified.
