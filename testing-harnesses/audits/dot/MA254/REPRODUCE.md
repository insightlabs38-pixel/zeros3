# Reproduce MA254

Independent preview from MA251 exact source `645dc0e172ad7036c4a85787b947d13dba2b086e8cf7dd43e01129bb42375114`, not a requirement for selected MA252. Apply visible-generation-preview.patch with patch --fuzz=0 -p1. Copy ma254_generation_test.go and the published MA253 file pin test without .txt; use DF46 root tests/testdata and inherited MA251 exact tests. Go 1.27, GOGC=73, GOMAXPROCS=2, two pinned CPUs, ext4 TMPDIR.
```sh
go test -v -count=1 -run '^TestMA254VisibleCatalogGen$'
go test -race -v -count=1 -run '^(TestMA254VisibleCatalogGen|TestMA253(PinnedCatalogEpoch|TransientMembershipMiss)|TestMA251Exact.*|TestSnapshotGC.*|TestFB11Snapshot(PageIndexGolden|PagesAndPortableCompatibility))$'
```
The visible-but-unacknowledged paths are tested via simulated final directory-sync errors. Raw archive SHA-256 validates the parts.
