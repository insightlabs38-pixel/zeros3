# Reproduce MA237

Base selected MA229 `174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
Go 1.27, two pinned CPUs, GOMAXPROCS=2, GOGC=73, ext4 TMPDIR.
Recreate real Git tree lists through [MA228](../MA228/REPRODUCE.md).
Copy the .go.txt files as native tests.

Apply observe-lab.patch independently for the five-arm controls:
```sh
MA237_GIT_TREES="$tree_dir" go test -v -count=1 \
 -run '^TestMA237(VerifiedUnion|GitUnion)$' zeros3.go ma237_union_test.go ma237_git_test.go
```
The native selector's exact name is TestMA237VerifiedUnion; to run
both use `-run '^TestMA237(VerifiedUnion|GitUnion)$'`. Mode 0/4
stock, 1 no-op visitor, 2 shared verified projection, 3 fresh cache
per root. The synthetic panel forces two GCs per stage; the Git
panel uses ordinary GC after one barrier.

Apply selected.patch in a separate pristine MA229 root along with
the recorded inherited tests. Native evidence uses:
```sh
go test -v -count=1 -run '^(TestDF45ProducerIdentity|TestMA229MetadataPageOwnedRows|TestMA227ExactGateAndFallback|TestFB11Snapshot.*|TestSnapshotList.*|TestSnapshotGC.*|TestBundle_RoundTripPreservesIdentityAndDeduplicates)$'
go test -race -v -count=1 -run '^(TestMA229MetadataPageOwnedRows|TestFB11Snapshot(PagesAndPortableCompatibility|PageSweepRandomized|PageIndexGolden|DeltaGolden)|TestSnapshotList.*|TestSnapshotGC.*|TestBundle_RoundTripPreservesIdentityAndDeduplicates)$'
go build zeros3.go
go vet zeros3.go
```
Separately run `go test -v -count=1 zeros3.go ma237_sweep_test.go`
on stock and selected; compare the MA237SWEEP line exactly.
