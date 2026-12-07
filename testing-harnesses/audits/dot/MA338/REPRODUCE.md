Choose exactly one source reconstruction:
1. Start from declared raw DF48, concatenate patches/df48-aggregate.patch.part-* in numeric order into df48-aggregate.patch, verify df48-aggregate.joined.sha256, and apply the joined patch.
2. If already on the exact MA337 audit overlay against DF47, apply patches/df47-to-df48-reconcile.patch instead.
Both produce bd098fc8efca1c376505d4d3f4f2e80b94747f8a9a19e680fbe4488a0a27347c (verified independently). Do not apply both. Use native tests from the DF48 close and affected audit fixtures from the predecessor chain; patch the composed MA262 fixture with ma262-fixture-compat.patch only for the selected test tree. The unchanged historical fixture serves as the expected-failing control on MA337.

    go test -short -v -count=1 -run '^Test(DF48|DF27|MA262|MA263|MA271|MA286|MA331|MA332|MA333|MA337|MA338|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|Manifest_CorruptOrMissingDetected|BulkRestore_UsesBulkAcrossServers)' .
    go test -short -race -v -count=1 -run '^Test(DF48|MA262CompactPanel|MA263SignedRangesBeyond4GiB|MA271OwnedPackAndUUIDFallback|MA331IdentityProjectionRequiresVerifiedManifest|MA333NativeProjection|MA337DigestParity|MA338SharedParserExact|Manifest_CorruptOrMissingDetected)' .
    go test -v -count=1 -run '^TestMA338SharedParserExact$' zeros3.go ma338_mark_bench_test.go ma338_shared_manifest_test.go
    go test -race -v -count=1 -run '^TestMA338SharedParserExact$' zeros3.go ma338_mark_bench_test.go ma338_shared_manifest_test.go
    go vet zeros3.go
    go build zeros3.go

Go 1.27, Linux ext4, GOGC=73, GOMAXPROCS=2. Mark-row micro: separately compile the common ma338_mark_bench_test.go on raw DF48 and combined source, and repeat raw DF48 last (A/A). Use taskset 5,6 and `go test -run '^$' -bench '^BenchmarkMA338DF48MarkRows$' -benchtime=150ms -count=5 zeros3.go ma338_mark_bench_test.go`. This is a borrowed-row parser gate, not whole-pass speed.

The final normal log is split in byte order. Concatenate v2-normal.log.part-* as v2-normal.share.log to verify raw/v2-normal.joined.sha256. Workspace prefixes, if present, are neutralized in published logs.
