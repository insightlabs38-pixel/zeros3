Selected base MA320 raw zeros3.go SHA-256 0a5a4d028bfb704398059af1a1c214651f43105a234febd4f405d1b40a0a05a5.
Apply selected.patch for ba010be617a9d7c255a49778053e1af24e1d5fb8e6df27d7b8a498f07d834f3f.
Copy code/selected to the root. Reproduce first comparator from MA321 with
initial-comparator.patch and code/bench. Go 1.27; timing CPU 5 P1, runtime
gates CPUs 3,4 P2, GOGC=73, ext4.

    go test -short -v -count=1 -run '^Test(MA322(LocalFirstOffsetOnBothTransports|SyncPlanPairs)|Sync_CDCEquivalenceWithOrdinaryPut|BulkSync_UsesBulkAndMatchesV1Stats|Replicate_Stats_DuplicateChunkReferencesNotDoubleCounted|SnapshotRestore_OneObject|MA320ChangingCodedModel)$' .
    go test -race -short -v -count=1 -run '^TestMA322LocalFirstOffsetOnBothTransports$' .
    go vet zeros3.go
    go build zeros3.go

Arms 0 and 2 stock; arm 1 preserves first offsets; arm 3 drops map at
return for relay use. Raw final-normal/race cover the same helper with
the local-safe default before the disjoint MA320 rebase.
