# Reproduce MA231

No engine source patch. Use the exact selected MA229 SHA-256
`174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
Copy the confirmed LR150 fixture and pack test files from
[LR150](../LR150/REPRODUCE.md), plus the two files in MA231/code,
to their recorded .go names. Recreate the pinned Git metadata only
via [MA228](../MA228/REPRODUCE.md).

Go 1.27, GOMAXPROCS=2, GOGC=73, two pinned CPUs, ext4 TMPDIR:
```sh
MA231_GIT_TREES="$tree_dir" go test -v -count=1 \
  -run '^TestMA231(BatchCutover|InterruptedActivation)$' \
  zeros3.go lr150_fixtures_test.go lr150_pack_test.go \
  ma231_cutover_test.go ma231_interrupt_test.go
```
Repeat with -race. The parent owns all scratch directories. Each
interruption fixture keeps a previously committed slab, invokes its
own test executable, and exits the child exactly at one point.
The child skips when invoked without fixture context. Published
layout evidence includes actual st_blocks for loose/pack/registry;
not directory inode/journal/device writes. Process exit is not power
loss and does not prove durability across filesystem faults.
