Baseline MA328 zeros3.go SHA-256 dc1a7103f8238e685c5e6cb096649053142d29251c5b7e872b045f1f68e61ccd.
Apply selected.patch for e086fe9ddd2155ae21de4d8dcdf08d0d39fd80fa5620e217145f04d1cbf27539.
For the root suite apply test-accessor.patch; it changes only the internal field read by one existing dry-run assertion. The historical MA322 micro-comparator used the eliminated internal helper; run it on its pinned tree, not the composed MA329 tree. Use a real Git checkout with the historical Git objects available to authority compatibility tests (or set GIT_DIR to that checkout).

    go test -v -count=1 -run '^TestMA329SignedOrderedCommit$' zeros3.go ma329_relay_test.go
    go test -short -v -count=1 -run '^Test(MA329|MA322Signed|MA323Signed|MA327BodyProofHeader|MA328ResponseBeforeRequestBodyCloses|DryRun_|Replicate_|ReplicateNamespace_|BulkRestore_|BulkSync_|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|FB02_SnapshotDescribeAndRestoreEquivalence|SnapshotRestore_)' .
    go test -short -race -v -count=1 -run '^Test(MA329|DryRun_(SingleObject|Recursive|PredictionMatchesActualExecution)|Replicate_(DestinationConflict|SourceOverwritten)|BulkRestore_|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|FB02_SnapshotDescribeAndRestoreEquivalence|SnapshotRestore_(OneObject|ZeroNewCASPayload|MetadataAndContentTypePreserved|ResumeMatchingPriorRestoreIsNoOp))' .
    go vet zeros3.go
    go build zeros3.go

Go 1.27, GOMAXPROCS=4, GOGC=73, local ext4, benchmark affinity 5–8.
Use ma329_signed_plan_test.go against both raws in separate directories. Compile both with go test -c specifying the two files. Run stock, selected, stock again on the same CPU affinity sequentially. Each MA329E2E row is occurrences, repetition, wall ns, process CPU ns, allocated bytes; five repeats per arm/size. Stock/candidate negotiate identical 64 distinct generated real CAS chunks; all exist in the destination CAS, not the namespace.
For the path and ablations:

    go test -run '^$' -bench '^BenchmarkMA329Relay$' -benchtime=140ms -count=5 zeros3.go ma329_relay_test.go ma329_dedup_ablation_test.go
    go test -run '^$' -bench '^BenchmarkMA329DedupAblation$' -benchtime=60ms -count=5 zeros3.go ma329_relay_test.go ma329_dedup_ablation_test.go

A/A is the same source comparator repeated. Allocation bytes are cumulative, distinct from resident peaks. No remote provider or WAN.

For confirmation, use GOMAXPROCS=2 and affinity 5,6. Alternate four rounds:
stock, selected, stock-repeat on even rounds; stock-repeat, selected, stock
on odd rounds. Label launches in e2e-confirm.log with round and arm. Given
the raw log files, `python3 code/aggregate.py raw` rebuilds all TSVs.
