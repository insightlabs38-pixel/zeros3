# Reproduce DF3

Use Linux and Go 1.27. The measured development store had two CPU quota cores, 8 GiB memory and 4 KiB filesystem blocks. Run performance trials serially. Keep the DF2-SATURATION coalescer disabled.

- For development, set `ZEROS3_DF3_FIXTURES` to a directory with `curl` and `cmark` subdirectories containing the original pinned DF0 and DF2 release archives. [DF0 sources](../DF0/REPRODUCE.md) · [cmark sources](../DF2/COMPATIBILITY.md)
- For independent confirmation, use clean checkout `db354441a9a96e96555c7bd81458ce593e2d73ad`. Verify the jq and libevent compressed SHA-256 values before setting `ZEROS3_DF3_CONFIRM=1`. Point `ZEROS3_DF3_FIXTURES` at the pinned family subdirectories. Download and verify a second copy before the reverse run. [Corpus pins](PREREGISTRATION.md) · [Frozen policy](CONFIRMATION.md)
- The existing old-reader checks take `ZEROS3_DF0_INPUT` and a `ZEROS3_DF2_LEGACY` binary from the pre-relative DF2 baseline in [DF2 reproduction](../DF2/REPRODUCE.md).

```sh
export GOMAXPROCS=2
go test -v -run '^(TestDF3CompiledOptimizer|TestDF3AllocationThreshold|TestDF3CmarkLoosePlacement|TestDF3RetentionSequence|TestDF3Scale|TestDF3PlacementOrder)$' -timeout 25m .
go test -v -run '^TestDF3NativePanel$/^cmark$/^n4$' -timeout 15m .
go test -v -run '^TestDF3NativePanel$/^curl$/^n4$/^(joint|joint-read)$' -timeout 12m .
go test -v -run '^TestDF3FixedBaselines$/^(curl|cmark)$' -timeout 12m .

ZEROS3_DF3_CONFIRM=1 go test -v -run '^TestDF3NativePanel$/^(jq|libevent)$' -timeout 35m .
ZEROS3_DF3_CONFIRM=1 go test -v -run '^TestDF3FixedBaselines$/^(jq|libevent)$' -timeout 15m .
ZEROS3_DF3_CONFIRM=1 ZEROS3_DF3_REVERSE=1 go test -v \
  -run '^TestDF3NativePanel$/^(jq|libevent)$/^n[24]$/^(archive|archive-packed|joint|joint-read)$' -timeout 25m .
ZEROS3_DF3_CONFIRM=1 go test -v -run '^TestDF3ServiceControls$' -timeout 10m .
ZEROS3_DF3_CONFIRM=1 go test -v -run '^TestDF3ReadMatchedControls$' -timeout 15m .

go test -race -run '^(TestDF3(CompiledOptimizer|AllocationThreshold)|TestGF7(TranslatedAuthority|PublicationCuts)|TestDF2(RelativeAuthorityNegotiation|CompactAuthorityEdges|LargeLegalFrame)|TestGF8CompiledSnapshotRepair|TestDF0GenericRepairDiscovery)$' -timeout 15m .
go build .
```

`DF2STORAGE` rows measure full allocation in the closed store. Snapshot and post-prune rows retain a single visible name, so use lane, fixture and the preceding visible prefix when pairing results. `DF3OPT` records modeled states, optimizer allocations, scan and search time, chosen authorities, actual disk-write counters, and compaction. `oracle_partitions=0` indicates that exact enumeration was skipped. `DF3READ` contains signed exact warm samples. `DF0READ` captures cold eviction and maintenance controls. Results should use medians rather than precise tail claims for these bounded trial sizes. Run `python3 collect.py raw-test.log` to preserve each event with its Go subtest context.

For a disposable store, the engine entry point is `zeros3 authority optimize -store PATH -archive -apply -finalize -compiled-transforms -joint-placement -pack-small`. Add `-cohort-exchange` to reproduce the exploratory joint arm. Omit `-apply` and `-finalize` to inspect a plan.
