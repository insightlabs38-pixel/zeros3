# Reproduce LR17

Use ZeroS3 qualified DF33 `0905867a182544959692acbef8fc6bce9179aab8`, Go 1.27.0, Python 3, and one local execution environment. Put the contents of `lab/`, pinned `zeros3.go` and `go.mod` in a disposable directory. The paper receipts require network only to fetch the cited PDFs; the experiments have no network dependency.

```sh
export GOMAXPROCS=4
mkdir -p raw patches
python3 patch.py zeros3.go variant-go
gofmt -w variant-go
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go variant-go >patches/guarded-export.patch || test "$?" = 1
go test -c -o lr17.test .
./lr17.test -test.run='^TestLR17(Exact|IndependentDigest)$' -test.v >raw/exact.log
./lr17.test -test.run='^$' -test.bench='BenchmarkLR17Order' -test.benchtime=2x -test.count=3 >raw/order.log
./lr17.test -test.run='^$' -test.bench='BenchmarkLR17Core' -test.benchtime=2x -test.count=3 >raw/core.log
bash phase2.sh "$(command -v go)" "$(go env GOCACHE)"
bash phase3.sh "$(command -v go)" "$(go env GOCACHE)" /path/to/pinned/zeros3/repo
bash wide.sh "$(command -v go)" "$(go env GOCACHE)"
python3 analyze.py
```

Fixture UUIDs are freshly generated. For exact stock/guard comparison run both on the same seeded immutable data, not separately seeded directories. The script compares plan checksums, native bundle output digests, logical byte counts, occurrence counts and distinct counts. The held-out source store uses native copy with its own new manifest per key. The core sort benchmark excludes cloning the owned input; order charges it. Stream-input benchmarks charge stateless descriptor generation to both resident and spooled arms. Full wire receipts include unchanged native footer and lengths; existing repository tests exercise actual import and signed restore.

The spooled prototype uses one temporary file and writes fixed 36-byte internal descriptors only. Publication, disk sync, crash recovery, and reader API integration are **not** implemented by that prototype. Scratch bytes are the logical run-file extent; max RSS is the process high-water mark for two iterations, not filesystem-cache memory. A true arbitrary-size memory guarantee would also require a bounded fan-in or recursive merges, because the current implementation has a fixed read buffer per run.
