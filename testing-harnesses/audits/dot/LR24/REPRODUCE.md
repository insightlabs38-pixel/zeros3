# Reproduce LR24

1. Use a clean detached checkout at `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356` on an ext4 filesystem and Go 1.27.0. The exact stock `zeros3.go` SHA-256 is `24a0756aa5f1af7bba90a06d34e568363ca84052a280a5da12542ac1ceabdad1`. Set `LR24_ROOT` to a disposable absolute path on the same filesystem and `BATCH` to this audit directory.
2. Acquire verified compressed bytes; never extract or run the input archives. Bridge URLs/digests are frozen older releases; holdout digests are published GitHub release asset SHA-256 values. Require enough TMPDIR space for one disposable store (under 100 MB on these runs).
3. Copy the test-only helper into the repository root, build, and run. No server leaves loopback; no product store, credentials, source send, external endpoint or actual discard is used.

```bash
python3 "$BATCH/code/acquire.py" "$BATCH/code/bridge.json" "$LR24_ROOT/fixtures/bridge"
python3 "$BATCH/code/acquire.py" "$BATCH/code/holdout.json" "$LR24_ROOT/fixtures/holdout"
cp "$BATCH/code/segment_test.go" lr24_segment_test.go
GOMAXPROCS=4 go test -c -o "$LR24_ROOT/test" .
bash "$BATCH/code/run.sh"
bash "$BATCH/code/diagnostics.sh"
python3 "$BATCH/code/summarize.py" "$LR24_ROOT/raw/matrix" > "$LR24_ROOT/matrix.tsv"
python3 "$BATCH/code/summarize.py" "$LR24_ROOT/raw/diagnostic" > "$LR24_ROOT/diagnostics.tsv"
```

`stat.Blocks*512` counts allocation of regular store files only; does not count directory inodes, journal outside the store, filesystem write amplification, physical media erases or S3 request fees. Samples after ingest/prune/reopen can miss an internal transient peak. `BytesWritten` is native output pack bytes, not device bytes. Pack physical size and live/dead stored payload use separate fields. Natural closure retains stock minimum segment size, including the normal close during offline prune; forced closure additionally calls the same native seal boundary before pruning. Raw runs identify individual measurements (UUID entropy changes a few compressed metadata bytes).

Production knobs corresponding to the test controls are `ZEROS3_SEGMENT_TARGET_MIB` and `-maintenance-max-rewrite-mib`. Do not interpret a soft target as a hard maximum or assume that existing oversized packs become smaller when changing the ingest target. Do not change production defaults from this experiment. Confirm live fractions, actual sealed sizes, rate of deferred sources and health of small reads before deployment.
