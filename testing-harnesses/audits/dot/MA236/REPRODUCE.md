# Reproduce MA236

Base MA229 source SHA-256
`174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
Apply MA235's persistent-slab-fence preview with zero fuzz in
scratch (it contains the read provider). Add the confirmed LR150
fixture/pack, MA231 cutover, MA235 fence test and ONE MA236 test.
The digest-only pilot is independently reproduced and expected to
fail the whole-slab removal assertion. Do not compile all variants.

Go 1.27, two pinned CPUs, GOMAXPROCS=2, GOGC=73 and ext4 TMPDIR
with Linux aligned punching supported:
```sh
go test -race -v -count=1 -run '^TestMA236PackedReclaimAndResurrection$' \
 zeros3.go lr150_fixtures_test.go lr150_pack_test.go ma231_cutover_test.go \
 ma235_fence_test.go ma236_reclaim_test.go
```
All mutations and ordinary missing-file/lock checks touch t.TempDir
stores only. The full read lease and writer lease are required in
this fixture; the selected development source remains unchanged.
