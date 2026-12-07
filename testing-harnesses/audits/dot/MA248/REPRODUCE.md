# Reproduce MA248

Use the same two closed real source files as [MA246](../MA246/REPRODUCE.md) and export MA246_BASE/MA246_OTHER. Go 1.27, GOMAXPROCS=2, two pinned CPUs, GOGC=73 and ext4 TMPDIR. Copy .go.txt sources without .txt.

For lab comparisons use the MA246 lab source plus ma246_diff_test.go and this unit's lr156_intersection_test.go. Run `go test -v -count=1 -run '^TestMA248(PartitionIntersections|BoundaryMatrix)$' *.go`. The early harness is preserved as a transparent control, not the final layout.
  
For exact qualification apply selected.patch with patch --fuzz=0 -p1 to MA247 SHA-256 `9ca51b414b4a170fda8bd094c8b7bfaca9c7b7af03557b3cac14fc4bc3fccd00`. Inherit original DF46 root tests/testdata and selected MA246 test source. Add ma248_exact_test.go. `go test -v -count=1 -run '^(TestMA248Exact(Partitions|Boundary)|TestObjectDiff_.*|TestMA246SelectedObjectDiff|TestDF45ProducerIdentity)$'`; rerun with -race excluding the last two inherited tests. Standalone Go build and vet qualified separately. Verify raw archive checksums before assembling.
