# Reproduce MA225

Start from [the exact MA224 composition](../MA224/REPRODUCE.md),
SHA-256 `55d839e3c4cb72c6dc1d4f134e5ced84f2516c42672f7eaf0ff1a38807cd9143`.
Apply `patch --fuzz=0 -p1 < patches/selected.patch` in a scratch
root with the unchanged closed-DF46 tests. Verify the output hash in
README. The stored portable and paged formats are unchanged.

Go 1.27, `GOMAXPROCS=2 GOGC=73 GOFLAGS='-p=1 -buildvcs=false'`,
two pinned CPUs, ext4 temp paths. Copy the .go.txt files to actual
`_test.go` files only in the corresponding test checkout.
```sh
go test -count=1 -v -run '^(TestSnapshotFormat|TestSnapshotCreate|TestSnapshotRestore|TestFB11(Snapshot|Bundle|DeltaChangesOnly)|TestBundle_RoundTripPreservesIdentityAndDeduplicates|TestRepBundleBackfillFullDeltaAndReuse|TestDF45ProducerIdentity)'
go test -race -count=1 -v -run '^(TestSnapshotFormat.*|TestSnapshotCreate_(ConcurrentPutsDuringCaptureYieldsCoherentSnapshot|ManyObjects|WeirdKeys)|TestSnapshotRestore_(MetadataAndContentTypePreserved|WeirdKeys)|TestFB11(SnapshotDeltaGolden|SnapshotPagesAndPortableCompatibility|DeltaChangesOnly)|Test(Bundle_RoundTripPreservesIdentityAndDeduplicates|RepBundleBackfillFullDeltaAndReuse))$'
go build zeros3.go
go vet zeros3.go
go test -count=1 -v -run '^TestMA225(Frame|Warm)' zeros3.go ma225_frame_test.go ma225_warm_test.go
```
The 256 MiB stress boundary is opt-in to the audit reproduction, not a
test wired into development CI. Run it with several GiB of spare RAM.

For reconstruction timing, in a separate copy apply
`patch --fuzz=0 -p1 < patches/lab-toggle.patch`, copy only
`ma225_rebuild_test.go.txt`, and run
`go test -count=1 -v -run '^TestMA225NativeRebuild$'`.
This builds two stock aliases and candidate in a single test process;
the switch is not present in the selected source.

Raw logs: concatenate the numbered archive parts, verify SHA256SUMS,
and extract. Benchmarks are from one cloud machine.
