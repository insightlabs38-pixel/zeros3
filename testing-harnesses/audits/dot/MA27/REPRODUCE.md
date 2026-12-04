# Reproduce MA27

Use qualified DF33 `0905867a182544959692acbef8fc6bce9179aab8` and Go 1.27. Copy the lab scripts into a disposable directory with the pinned `zeros3.go` and `go.mod`. Build a local test binary, generate fixtures once, then use the exact shared read-only fixture root for all native probes.

```sh
go="$(command -v go)"
mkdir -p raw patches variants
python3 dense.py zeros3.go variants/dense.go
"${go}fmt" -w variants/dense.go
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go variants/dense.go >patches/dense.patch || test "$?" = 1
python3 migration.py zeros3.go variants/migration.go
"${go}fmt" -w variants/migration.go
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go variants/migration.go >patches/migration.patch || test "$?" = 1
go test -c -o stock.test .
MA27_GENERATE="$PWD/fixtures" ./stock.test -test.run='^TestMA27MakeFixtures$' -test.v
MA27_FIXTURES="$PWD/fixtures" ./stock.test -test.run='^TestMA27(Wire|ChunkPlanner)$' -test.v
bash phase2.sh "$(command -v go)" "$(go env GOCACHE)"
python3 analyze.py
```

The 30 `WIRE` lines are real export output digests, length and counters; newer native dense cases add `DENSE` lines. Compare receipts produced on the exact same Store files; UUIDs within each fresh ingest are intentionally unique, so regenerating the Store does not reproduce the historical receipts byte-for-byte. The test verifies full bundles through the native parser and checks each exported footer SHA against an independent digest. For deltas the repository's native import tests are separate. No external service or credentials.

The additive patches are diffed independently against the pin, not against one another. Apply only the exact documented qualified stack if rerunning final qualification. The adaptive plan patch retains the flat planner as its reference. The migration comparison publishes only into disposable output dirs and includes destination deep verification and durable publication. Scratch counts are Go allocations, not filesystem allocation or process RSS.

Then run `bash migration-run.sh "$(command -v go)" "$(go env GOCACHE)"` for the migration pairs. With the pinned repository available locally, `bash qualify.sh "$(command -v go)" /path/to/zeros3 "$(go env GOCACHE)" parse,proofwrite,headers,buf,sha yes` creates the exact selected stack, performs focused native/race testing and a second paired full/atomic screen, and builds the zero-dependency engine. Rerun `python3 analyze.py` after each complete phase.

For the original broad five-pair screen, generate an independent `parse,proofwrite,headers,buf` candidate with `variants.py`, and run `BenchmarkMA27Native` at four iterations with identical `MA27_FIXTURES`, alternating candidate-first/stock-first on five rounds. Name receipts `raw/batch-N-stock.log` and `raw/batch-N-initial.log`. The planner-only stock research experiment is `./stock.test -test.run='^$' -test.bench=BenchmarkMA27Planner -test.benchtime=3x -test.count=5`.

The optional adjacent cumulative verification uses `cumulative.sh` with the same pin and audit branch fetched; it applies the MA25 and MA26 stacks plus this one only in a disposable local archive.
