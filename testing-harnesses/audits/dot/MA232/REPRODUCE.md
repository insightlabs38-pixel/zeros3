# Reproduce MA232

MA229 exact source
`174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
No source diff. Copy the confirmed LR150 fixture and pack test files,
[MA231's cutover test](../MA231/REPRODUCE.md), and the two MA232 code
files into a scratch root as actual .go files. Go 1.27, GOMAXPROCS=2,
GOGC=73, two pinned CPUs and ext4 TMPDIR.

```sh
go test -v -count=1 -run '^TestMA232' zeros3.go lr150_fixtures_test.go \
  lr150_pack_test.go ma231_cutover_test.go ma232_log_test.go ma232_synced_test.go
go test -race -v -count=1 -run '^TestMA232(RegistryLifecycle|LogWriteWork)$' \
  zeros3.go lr150_fixtures_test.go lr150_pack_test.go ma231_cutover_test.go ma232_log_test.go
```
Mode 0/2 = identical full snapshot, 1 = append prefix/cursor.
The pinned lab compares additive/retired mapping semantics and
open cost, not integrity under power loss or concurrent normal
writers. MA231's staged-pack lock/fence requirements still apply.
