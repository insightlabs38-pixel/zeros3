# Reproduce MA242

Base is selected MA239 at source SHA-256 `9d559786c0ee85c193796f42d32a27532a2631550597b73d3772ddd299e4938b`. Apply either patch independently using patch --fuzz=0 -p1. Use Go 1.27, GOGC=73, GOMAXPROCS=2, an ext4 TMPDIR and a pinned pair of CPUs. Git fixture paths and blob relations are obtained from [MA228](../MA228/REPRODUCE.md).
```sh
MA242_GIT_TREES="$tree_dir" go test -v -count=1 -run '^TestMA242FullSnapshotMatrix$' zeros3.go lr153_data_test.go ma242_full_test.go
```
Run that for the lab patch with .txt stripped. For the selected patch use the original DF46 testdata alongside all frozen root tests, the MA229/MA239 specific tests, lr153_data_test.go and ma242_selected_test.go. Again pass MA242_GIT_TREES:
```sh
go test -v -count=1 -run '^(TestMA242SelectedSnapshot|TestMA239SelectedFragmentExact|TestMA229MetadataPageOwnedRows|TestDF45ProducerIdentity|TestFB11Snapshot.*|TestSnapshot(List|GC|Restore).*|TestBundle_.*)$'
go test -race -v -count=1 -run '^(TestMA242SelectedSnapshot|TestMA239SelectedFragmentExact|TestMA229MetadataPageOwnedRows|TestFB11Snapshot(PagesAndPortableCompatibility|PageSweepRandomized|PageIndexGolden)|TestSnapshotList.*|TestSnapshotGC.*|TestBundle_RoundTripPreservesIdentityAndDeduplicates)$'
go build zeros3.go
go vet zeros3.go
```
Raw parts can be assembled after checking SHA256SUMS. First failed runs miss goldens (not the algorithm); do not omit testdata.
