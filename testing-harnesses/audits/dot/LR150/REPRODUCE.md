# Reproduce LR150

Base: MA229 SHA-256
`174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
No engine source patch for this lab. Save the confirmed fixture and
pack .go.txt files as real test files before compiling. The prior
pilot file is kept separately and must not be compiled with them.
Generate the Git trees as in [MA228](../MA228/REPRODUCE.md).

Go 1.27, two pinned CPUs, GOMAXPROCS=2, GOGC=73, real ext4 TMPDIR:
```sh
LR150_GIT_TREES="$tree_dir" go test -v -count=1 -run '^TestLR150RetainedPagePacks$' \
  zeros3.go lr150_fixtures_test.go lr150_pack_test.go
```
The test requests aligned holes only on owned synthetic lab packs.
It asserts actual st_blocks, requires hole support, and makes no
claim about TRIM/device allocation. Mode 0 whole-file deletion, 1
interior aligned discard, 2 low-live-fraction survivor rewrite.
Mode 2's official result uses confirm.log; the separately saved
pilot compacts from already-verified fixture bytes instead of actual
on-disk survivors and is not used for the migration decision.
