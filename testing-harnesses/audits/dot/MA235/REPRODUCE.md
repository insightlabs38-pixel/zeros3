# Reproduce MA235

Use exact MA229 source
`174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
Build the unmodified baseline reader with ma235_old_test.go:
```sh
go test -c -o "$scratch/legacy.test" zeros3.go ma235_old_test.go
```
Apply persistent-slab-fence-preview.patch to an independent scratch
copy with zero fuzz. It includes MA234's loader hooks. Add confirmed
LR150 fixtures and pack code, MA231's cutover code, and the MA235
test as .go. Go 1.27, two pinned CPUs, GOMAXPROCS=2 GOGC=73,
ext4 TMPDIR.
```sh
MA235_OLD_READER="$scratch/legacy.test" go test -race -v -count=1 \
 -run '^TestMA235PersistentSlabFence$' zeros3.go lr150_fixtures_test.go \
 lr150_pack_test.go ma231_cutover_test.go ma235_fence_test.go
```
The marker only exists in scratch fixtures. The earlier ordinary
panel is preserved; the exact race version adds stricter slab span
structure and distinguishes paged reuse from plain flat publish.
