# Reproduce MA37

Work in a detached DF38 checkout at 7a97e801e273c9a56317590a25b14cfd5549bb70 on Linux/amd64 with Go 1.27.0. Set BATCH to this audit directory and ROOT to a disposable ext4 directory. Keep separate stock, adaptive and fixed checkouts; apply only one of the matching patches to each. The underlying production directory is never touched.

```bash
mkdir -p "$ROOT/tmp"
python3 "$BATCH/../LR24/code/acquire.py" "$BATCH/code/corpus.json" "$ROOT/fixtures"
cp "$BATCH/../LR24/code/segment_test.go" lr24_segment_test.go
cp "$BATCH/../LR26/code/resident_test.go" lr26_resident_test.go
cp "$BATCH/../LR26/code/transition_test.go" lr26_transition_test.go
cp "$BATCH/code/bootstrap_test.go" ma37_bootstrap_test.go
# For adaptive/fixed checkout only, also copy the planner and existing test helpers.
# cp "$BATCH/code/planner_test.go" ma37_planner_test.go
# cp "$BATCH/code/existing_test.go" ma37_existing_test.go
go test -c -o "$ROOT/stock" .
# Build adaptive/fixed binaries with their respective patch and the same helpers.
# Use MA37_LANE=fixed for the fixed variant's planner unit test.
for mode in stock adaptive fixed; do
  TMPDIR="$ROOT/tmp" GOMAXPROCS=1 MA37_N=131072 MA37_PER=1024 MA37_LIMIT=512 \
    "$ROOT/$mode" -test.run '^TestMA37BootstrapInventory$' -test.v
done
for seal in 256 16384; do
  TMPDIR="$ROOT/tmp" GOMAXPROCS=1 MA37_CORPUS="$ROOT/fixtures" MA37_SEAL_EVERY=$seal \
    MA37_EXPORT_DIR="$ROOT/source-$seal" ZEROS3_SEGMENT_TARGET_MIB=1 \
    "$ROOT/stock" -test.run '^TestMA37ArchiveBootstrap$' -test.v
  for mode in stock adaptive; do
    TMPDIR="$ROOT/tmp" GOMAXPROCS=1 MA37_CORPUS="$ROOT/fixtures" MA37_SEAL_EVERY=$seal \
      MA37_IMPORT_DIR="$ROOT/source-$seal" ZEROS3_SEGMENT_TARGET_MIB=1 \
      "$ROOT/$mode" -test.run '^TestMA37ArchiveBootstrap$' -test.v
  done
done
```

For selective/medium inventory controls use 8192/1024 and 16384/256 for MA37_N/MA37_PER. Repeats rotate the order of the binaries. The benchmark samples incremental RSS with the prior store closed before first build and validates copies against a separate resident reference opened only after measurement. Import copies the exact sealed pack and journal snapshot before indexing so asynchronously produced archive pack boundaries cannot confound the comparison. Existing-run append qualification uses only healthy native pack files and signed loopback reads.
