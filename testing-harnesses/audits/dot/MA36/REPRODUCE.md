# Reproduce MA36

Use a detached unmodified DF38 checkout at 7a97e801e273c9a56317590a25b14cfd5549bb70, Go 1.27.0, Linux and a fresh scratch filesystem. Set BATCH to this folder, ROOT to a fresh temporary path, and PRISTINE to a separate pristine zeros3.go. Known stock source SHA-256: 0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9.

```bash
mkdir -p "$ROOT/tmp"
python3 "$BATCH/../LR24/code/acquire.py" "$BATCH/code/corpus.json" "$ROOT/fixtures"
cp "$BATCH/../LR24/code/segment_test.go" lr24_segment_test.go
cp "$BATCH/code/stream_test.go" ma36_stream_test.go
cp "$BATCH/code/native_test.go" ma36_native_test.go
python3 "$BATCH/code/variants.py" "$PRISTINE" ma36_variants_test.go screen
gofmt -w ma36_variants_test.go
go test -c -o "$ROOT/stock" .
TMPDIR="$ROOT/tmp" GOMAXPROCS=1 "$ROOT/stock" \
  -test.run '^TestMA36(VerifiedStreamAllocations|PartialIOIdentity)$' -test.v
git apply "$BATCH/patches/owned-capped.patch"
go build -o "$ROOT/zeros3" zeros3.go
go test -c -o "$ROOT/selected" .
for a in coreutils-9.11.tar.xz zstd-1.5.7.tar.gz libarchive-3.8.9.tar.gz; do
  TMPDIR="$ROOT/tmp" MA36_CORPUS="$ROOT/fixtures" MA36_ARCHIVE="$a" ZEROS3_SEGMENT_TARGET_MIB=1 GOMAXPROCS=1 \
    "$ROOT/selected" -test.run '^TestMA36ArchiveStream$' -test.v
done
```

Each patch starts from pristine source, not another patch. Apply selected alternatives independently. Native assessments run entirely against scratch stores and signed loopback requests. The released archive bytes are not unpacked or executed. CPU measurements describe the checked row scanner, not an end-to-end S3 request or whole maintenance pass.
