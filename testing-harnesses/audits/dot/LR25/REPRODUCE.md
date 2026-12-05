# Reproduce LR25

Use Go 1.27.0 on Linux/amd64 in a disposable detached checkout of `7a97e801e273c9a56317590a25b14cfd5549bb70` on ext4. Pristine `zeros3.go` sha256 is `0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9`. Set `BATCH` to this directory and `ROOT` to an empty scratch directory; do not point it at a deployed store. All PUT/DELETE, snapshot, segment, repack and signed checks are on disposable local stores. The source archives are inert compressed bytes and are not executed or unpacked.

```bash
mkdir -p "$ROOT/tmp"
python3 "$BATCH/../LR24/code/acquire.py" "$BATCH/code/corpus.json" "$ROOT/fixtures"
cp "$BATCH/../LR24/code/segment_test.go" lr24_segment_test.go
for file in intersection io holdout product; do
  cp "$BATCH/code/${file}_test.go" "lr25_${file}_test.go"
done
python3 "$BATCH/code/reference.py" zeros3.go lr25_reference_test.go
gofmt -w lr25_reference_test.go
go test -c -o "$ROOT/stock" .
for size in 131072 32768; do
  TMPDIR="$ROOT/tmp" GOMAXPROCS=1 LR25_N="$size" ZEROS3_LOCATOR_ROW_CACHE_KIB=0 \
    "$ROOT/stock" -test.run '^TestLR25(NativeRunIntersection|RunIODensity)$' -test.v
done
git apply "$BATCH/patches/prefix16.patch"
go build -o "$ROOT/zeros3" zeros3.go
go test -c -o "$ROOT/prefix" .
TMPDIR="$ROOT/tmp" GOMAXPROCS=1 ZEROS3_LOCATOR_ROW_CACHE_KIB=0 \
  "$ROOT/prefix" -test.run '^TestLR25ProductionPanel$' -test.v
for file in coreutils-9.7.tar.xz coreutils-9.11.tar.xz zstd-1.5.7.tar.gz; do
  TMPDIR="$ROOT/tmp" LR25_CORPUS="$ROOT/fixtures" LR25_ARCHIVE="$file" LR25_PRODUCT=1 \
    ZEROS3_SEGMENT_TARGET_MIB=1 ZEROS3_LOCATOR_ROW_CACHE_KIB=0 GOMAXPROCS=1 \
    "$ROOT/prefix" -test.run '^TestLR25RetiredArchiveRuns$' -test.v
done
```

Use a dedicated CPU if available. On the warm arm, warm the arm once then time multiple executions. On the hinted-cold arm, call POSIX_FADV_DONTNEED only on these scratch run files, then time one execution. This cannot evict the application-level cache; the confirmation panel disables that separately. Measure process `rchar`, `read_bytes` and elapsed time independently: short sequential reads can induce more read-ahead yet complete sooner than scattered I/O. Nobody drops kernel-global caches.
