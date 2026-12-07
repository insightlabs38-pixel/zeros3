# Reproduce MA239

Start on selected MA237 source SHA-256 `2130a8ab09f4b488e818475c1993d1d8b60d924be7630d78bbe0393c290301c5`. Apply either patch independently with `patch --fuzz=0 -p1`. Rename the relevant native tests under code from .go.txt to .go. Go 1.27, two pinned CPUs, GOMAXPROCS=2, GOGC=73, ext4 TMPDIR.

Lab:
```sh
MA239_GIT_TREES="$tree_dir" go test -count=1 -v -run '^TestMA239' zeros3.go ma239_union_test.go ma239_git_test.go ma239_fragment_test.go
```
Recreate Git tree lists through [MA228](../MA228/REPRODUCE.md). Exact patch: add copied inherited MA229 ownership test and new ma239_fragment_exact_test.go to the closed DF46 tests. Run `go test -count=1 -v -run '^(TestMA239SelectedFragmentExact|TestDF45ProducerIdentity|TestMA229MetadataPageOwnedRows|TestFB11Snapshot.*|TestSnapshotList.*|TestSnapshotGC.*|TestBundle_RoundTripPreservesIdentityAndDeduplicates)$'`; race-select the same affected scopes without the optional large scale/archive tests (names in exact-race.log). Then run `go build zeros3.go` and `go vet zeros3.go`. To unpack receipts, check SHA256SUMS and pipe the sorted archive parts into tar -xz.
