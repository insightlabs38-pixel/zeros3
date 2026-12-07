# Reproduce MA238

Take exact MA229 and apply MA235's persistent slab fence preview.
Apply combined-proof-preview.patch on that resulting source with
zero fuzz. It only ports the verified page observer/projection; the
test calls it while holding the native Store leases. Add confirmed
LR150 fixture/pack test files, MA231 cutover test and the two
MA238 tests as .go files. For lifecycle, also add MA235 fence test
(the MA235 old-reader dependency is not invoked by MA238).
Use Go 1.27, GOMAXPROCS=2, GOGC=73, two pinned CPUs, ext4 TMPDIR
and the pinned Git tree lists from MA228.

```sh
MA238_GIT_TREES="$tree_dir" go test -race -v -count=1 \
 -run '^TestMA238MixedProofUnderLeases$' zeros3.go \
 lr150_fixtures_test.go lr150_pack_test.go ma231_cutover_test.go ma238_lease_test.go
go test -race -v -count=1 -run '^TestMA238ProjectedRetirement$' zeros3.go \
 lr150_fixtures_test.go lr150_pack_test.go ma231_cutover_test.go \
 ma235_fence_test.go ma238_reclaim_test.go
```
Use the normal-run receipt for timings. The race repeat includes
the extra damaged-page control. All mutations touch only scratch
stores created by the tests, never a user store.
