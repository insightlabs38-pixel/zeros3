# Reproduce LR26

Use Linux/amd64, Go 1.27.0, and a fresh detached DF38 checkout at 7a97e801e273c9a56317590a25b14cfd5549bb70 on ext4. Verified pristine source SHA-256 0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9. Set BATCH to this directory and ROOT to a disposable path on the same filesystem. The archive inputs are inert compressed bytes and are not unpacked or executed.

```bash
mkdir -p "$ROOT/tmp"
python3 "$BATCH/../LR24/code/acquire.py" "$BATCH/code/corpus.json" "$ROOT/fixtures"
cp "$BATCH/../LR24/code/segment_test.go" lr24_segment_test.go
for lane in resident native order transition; do
  cp "$BATCH/code/${lane}_test.go" "lr26_${lane}_test.go"
done
go test -c -o "$ROOT/stock" .
for cap in 0 512 2048 8192 32768; do
  TMPDIR="$ROOT/tmp" GOMAXPROCS=1 LR26_LIMIT=$cap ZEROS3_LOCATOR_ROW_CACHE_KIB=0 \
    "$ROOT/stock" -test.run '^TestLR26ResidentReopen$' -test.v
done
for cap in 0 512 2048 8192; do
  TMPDIR="$ROOT/tmp" GOMAXPROCS=1 LR26_LIMIT=$cap LR26_CORPUS="$ROOT/fixtures" \
    ZEROS3_SEGMENT_TARGET_MIB=1 "$ROOT/stock" -test.run '^TestLR26ArchiveChurn$' -test.v
done
for cap in 512 8192 32768; do
  TMPDIR="$ROOT/tmp" GOMAXPROCS=1 LR26_BUILD_LIMIT=$cap \
    "$ROOT/stock" -test.run '^TestLR26DecoupleBuildAndSteadyGeometry$' -test.v
done
```

TestLR26QueryShape additionally reads LR26_LIMIT (512 or 8192) and ZEROS3_LOCATOR_ROW_CACHE_KIB (0 or 4096). With zero application cache only, it samples eviction-hinted lookup as well as warmed query profiles. The 2 MiB source geometry control uses LR26_LIMIT=512 and ZEROS3_SEGMENT_TARGET_MIB=2. For the post-scan-cost control, separately apply MA36/patches/owned-capped.patch to a fresh copy, build its binary with the same tests, and rerun the archive test at 512 and 8192.

All caps use existing native behavior. The test seams set locator residency only inside a separate process; production maps this to ZEROS3_LOCATOR_RESIDENT. Eviction hints touch only each disposable metadata run and are not guaranteed. Device bytes and app point-row counters are reported separately. The 2 ms peak RSS panel is a sample, not an exact upper bound. No kernel-global flush, live-store switching or production mutation is proposed.
