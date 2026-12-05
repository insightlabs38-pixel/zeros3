# Reproduce MA35

- Work in an empty detached DF37 checkout at `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356` with Go 1.27.0. Unmodified `zeros3.go` SHA-256 is `24a0756aa5f1af7bba90a06d34e568363ca84052a280a5da12542ac1ceabdad1`.
- Set `BATCH` to this audit directory, `ROOT` to a disposable workspace on ext4, and `PRISTINE` to a copy of exact stock `zeros3.go`. A benchmark variant created from a patched copy is not a valid baseline.
- The archives are unexecuted inert bytes. The pinned corpus hashes are checked both at acquisition and in the test. Python uses only the first 12 MiB; libarchive uses the complete aligned prefix. Groups are 2 KiB fragments for a reproducible many-small-object store, not production upload traces.

```bash
mkdir -p "$ROOT/tmp"
python3 "$BATCH/../LR24/code/acquire.py" "$BATCH/code/archives.json" "$ROOT/fixtures"
cp "$BATCH/../LR24/code/segment_test.go" lr24_segment_test.go
cp "$BATCH/code/screen_test.go" ma35_screen_test.go
cp "$BATCH/code/native_test.go" ma35_native_test.go
cp "$BATCH/code/matched_test.go" ma35_matched_test.go
cp "$BATCH/code/isolate_test.go" ma35_isolate_test.go
python3 "$BATCH/code/variants.py" "$PRISTINE" ma35_variants_test.go benchmark
gofmt -w ma35_variants_test.go
go test -run '^TestMA35PackUsageExact$' -v
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkMA35PackUsage' -benchtime 110ms -count 3
GOMAXPROCS=1 go test -run '^TestMA35(MatchedCPU|IsolateDenseDispatch)$' -v
git apply "$BATCH/patches/split.patch"
go build -o "$ROOT/zeros3" zeros3.go
go test -c -o "$ROOT/fixture-test" .
for file in libarchive-3.8.7.tar.gz Python-3.13.0.tgz; do
  TMPDIR="$ROOT/tmp" GOMAXPROCS=1 ZEROS3_SEGMENT_TARGET_MIB=1 \
    MA35_CORPUS="$ROOT/fixtures" MA35_ARCHIVE="$file" MA35_DENSE_DIAG=1 \
    MA35_DISK_DIAG=1 MA35_NATIVE_TIMING=1 MA35_CONTROL_PRODUCTION=1 \
    "$ROOT/fixture-test" -test.run '^TestMA35NativeRetention$' -test.v
done
```

Narrow independent engine experiments are sibling patches, not a patch stack; apply them one at a time to a fresh baseline. The software does not write a real user's store and runs all HTTP inside the local test process. Use a dedicated core for confirmation and record work counts rather than extrapolate from background compilation or VM wall time.
