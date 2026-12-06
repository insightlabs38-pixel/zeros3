# Reproduce MA233

Base MA229 SHA-256
`174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
No engine source diff. Use confirmed LR150 fixture/pack, MA231
cutover, MA232 delta and original LR151 checkpoint files; save
MA233/code/ma233_rotate_test.go.txt as ma233_rotate_test.go.
The pilot is separate and is not built with the final test.

Go 1.27, GOMAXPROCS=2, GOGC=73, two pinned CPUs and ext4 TMPDIR:
```sh
go test -race -v -count=1 -run '^TestMA233BoundedPrefixRotation$' zeros3.go \
  lr150_fixtures_test.go lr150_pack_test.go ma231_cutover_test.go \
  ma232_log_test.go lr151_checkpoint_test.go ma233_rotate_test.go
```
Fixture child exits via os.Exit at six expected boundaries. One
non-stop control retires its old prefix in the same operation.
It skips outside a child request. Every parent scratch fixture has
exclusive ownership; no real external store, execution or migration.
Raw standard, retry-race and refusal-race receipts are distinguished.
