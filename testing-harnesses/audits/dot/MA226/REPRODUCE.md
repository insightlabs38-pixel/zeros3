# Reproduce MA226

Start at the exact selected MA225 source (see [ledger](../RECENT_DF46.md)),
SHA-256 `0341c4d2d7c6e0b806ea8f881cd89aa916db20adf838b869264249cb28c5a7da`,
and unchanged closed-DF46 tests. Go 1.27, two pinned CPUs, ext4 TMPDIR,
`GOMAXPROCS=2 GOGC=73 GOFLAGS='-p=1 -buildvcs=false'`.

1. Save the documented .go.txt tests as .go. Run the controlled
   panel on MA225 with `go test -v -count=1 zeros3.go ma226_read_test.go`.
2. Independently apply [catalog-lab.patch](patches/catalog-lab.patch)
   to MA225 using zero fuzz. Run
   `go test -v -count=1 zeros3.go ma226_catalog_test.go`.
3. Apply [selected.patch](patches/selected.patch) to pristine MA225.
   It is the only selected diff. Verify SHA-256 in README.
4. On a copy of that result apply [confirm-lab.patch](patches/confirm-lab.patch)
   and run `go test -v -count=1 zeros3.go ma226_catalog_confirm_test.go`.
   This switch calls the exact selected helper or its stock false arm.
5. On the real selected result (without lab switch):
```sh
go test -v -count=1 -run '^(TestMA226ExactReadLimitAndReuse|TestSnapshotList.*|TestSnapshotGC.*|TestFB11Snapshot(PagesAndPortableCompatibility|PageSweepRandomized)|TestFB02_SnapshotDescribeAndRestoreEquivalence|TestBundle_RoundTripPreservesIdentityAndDeduplicates|TestDF45ProducerIdentity)$'
go test -race -v -count=1 -run '^(TestMA226ExactReadLimitAndReuse|TestSnapshotList.*|TestSnapshotGC.*|TestFB11Snapshot(PagesAndPortableCompatibility|PageSweepRandomized)|TestFB02_SnapshotDescribeAndRestoreEquivalence|TestBundle_RoundTripPreservesIdentityAndDeduplicates)$'
go test -v -count=1 zeros3.go ma226_above_test.go
go build zeros3.go
go vet zeros3.go
```

Timed read-only panels include file open/read, optional full validation,
and no untimed fixture creation. Native timed catalog runs include
directory scan, bounded read, CRC/JSON/schema checks and projection.
Compare mode 4 vs 0 in the six-arm screen and mode 1 vs 0 in confirm;
3 and 2 respectively are physically identical stock controls. Logs
include one discarded empty-filter receipt (no tests ran) followed by
the actual 96-observation holdout. No output from the discarded attempt
appears in the reported data.
