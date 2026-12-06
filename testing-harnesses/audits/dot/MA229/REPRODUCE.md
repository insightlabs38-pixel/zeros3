# Reproduce MA229

Start from MA227 scratch source, SHA-256
`e942567b869dd8c1da4c660593841f67be33feb3a0b88d6d5473fb0382b7c4b8`;
Go 1.27, GOMAXPROCS=2, GOGC=73, 2 pinned CPUs and ext4 TMPDIR.
Copy the .go.txt files as actual _test.go files. Generate the three
pinned read-only tree listings exactly as in [MA228](../MA228/REPRODUCE.md).

For measurements apply [page-scratch-lab.patch](patches/page-scratch-lab.patch)
with zero fuzz in a disposable MA227 root. Run
```sh
MA229_GIT_TREES="$tree_dir" go test -v -count=1 \
  -run '^TestMA229(NativePageScratch|GitCatalog)$' \
  zeros3.go ma229_rank_test.go ma229_git_test.go
go test -v -count=1 -run '^TestMA229MetadataPageOwnedRows$' \
  zeros3.go ma229_ownership_test.go
```
Modes 0/4 are stock, 1 scratch only, 2 stack hex only, 3 both.

For qualification apply only [selected.patch](patches/selected.patch)
to fresh MA227. Keep the closed-DF46 tests, plus the documented MA227
and MA229 tests. No lab toggles or Git listing dependencies:
```sh
go test -v -count=1 -run '^(TestMA229MetadataPageOwnedRows|TestMA227ExactGateAndFallback|TestFB11Snapshot.*|TestSnapshotList.*|TestDF45ProducerIdentity|TestBundle_RoundTripPreservesIdentityAndDeduplicates)$'
go test -race -v -count=1 -run '^(TestMA229MetadataPageOwnedRows|TestFB11Snapshot(PagesAndPortableCompatibility|PageSweepRandomized|PageIndexGolden|DeltaGolden)|TestSnapshotList.*|TestBundle_RoundTripPreservesIdentityAndDeduplicates)$'
go build zeros3.go
go vet zeros3.go
```
