# Persisted history callers: reproduction

The point-lookup probe's [fixture](../history-point-reproduction/README.md) is reused. Copy its history point helper and signed probe, and the sibling probe here, into disposable root-package test files for each arm. Use exactly the same shared committed fixture with AUDIT_HISTORY_POINT_FIXTURE. Compare checksum logs for the reopened object and v1/v3 signed responses. The first baseline and evaluated branches should use the same Go version and architecture. The audit used Go 1.27.0 on Linux amd64.

```sh
GOMAXPROCS=2 go test -c -o histories.test .
./histories.test -test.run='^TestAudit(History(LivenessHoldout|SiblingOwnership|SignedDescriptors)|PersistedHistoryPointExact)$' -test.v
./histories.test -test.run='^$' -test.bench='^BenchmarkAuditRepManifestLiveness$' -test.benchmem -test.benchtime=210ms
./histories.test -test.run='^$' -test.bench='^BenchmarkAuditPersistedHistoryPoint$/^(small|medium|wide)$/^full-list$' -test.benchmem -test.benchtime=210ms
```

Use three baseline/candidate/baseline brackets, not simultaneous workloads. Report warm current-root as a separate control, and separate earliest hit, latest hit and miss. The compiled binary must use the same fixture aliases and archive IDs. Predicate equality here is manifest ID for liveness, not the archived version ID.

Reserved-first-append experimental arm: apply history-append-arm.py to the point-lookup implementation in a disposable tree, add history-append-probe.go.txt as a root test, and compare BenchmarkAuditHistoryPreparedAppend. The proof covers pre-journal preparation only; real fsync and writer timing are distinct. Keep this patch experimental until wider evidence supports it.
