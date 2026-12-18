# Reproducing persisted history lookup
Use Linux and the same Go toolchain for every arm. The audit used Go 1.27.0 on amd64; separate amd64/arm64 cross-builds check buildability, not performance. In disposable worktrees at the pre-change and accepted native commits, copy `history-point-probe.go.txt` and `history-root-scan.go.txt` from this directory into the root as `audit_history_point_probe_test.go` and `audit_history_root_scan_test.go`. Build the two test binaries without producer rewrites. Keep the fixture outside both worktrees on the same local volume. The first oracle invocation creates the store and reopens a generation; subsequent arms share that same store, serially. Do not compare hashes from independently created stores (manifest IDs and timestamps can differ).
```sh
GOMAXPROCS=2 go test -c -o history.test .
# Repeat compilation in the other worktree.
export AUDIT_HISTORY_POINT_FIXTURE=/absolute/path/to/fresh/audit-fixture
./history.test -test.run='^TestAuditPersistedHistoryPointExact$' -test.v
./history.test -test.run='^$' \
  -test.bench='^BenchmarkAudit(PersistedHistoryPoint|HistoryRootScan)$' \
  -test.benchtime=170ms -test.benchmem
```
Use three or more independent baseline/candidate/baseline brackets. A candidate wins a bracket only if it beats both flanks. Compare point hit by position and miss, plus the root scan and full-list controls. A/B effects are lookup-local; neither the archive page nor the signed manifest authentication moved or changed.
