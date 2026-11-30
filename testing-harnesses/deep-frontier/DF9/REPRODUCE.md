# Reproduce DF9

The inputs are public gzip release artifacts. The [manifest](fixtures.tsv)
pins both the stored bytes and independently inflated bytes. The
fetcher checks both digests and gzip integrity with Python's gzip
decoder before installing a fixture.

```sh
df9=testing-harnesses/deep-frontier/DF9
scratch=/tmp/zeros3-df9
mkdir -p "$scratch"
python3 "$df9/fetch.py" development "$scratch/dev"
python3 "$df9/fetch.py" confirmation "$scratch/confirm-a"
python3 "$df9/fetch.py" confirmation "$scratch/confirm-b" --reverse
export GOMAXPROCS=2
go test -c -o "$scratch/df9.test" .
ZEROS3_DF9_DEVELOPMENT="$scratch/dev" "$scratch/df9.test" \
  -test.v -test.run '^TestDF9PageAwareDevelopment$' -test.timeout=35m > "$scratch/dev.log"
ZEROS3_DF9_CONFIRMATION="$scratch/confirm-a" "$scratch/df9.test" \
  -test.v -test.run '^TestDF9PageAwareConfirmation$' -test.timeout=35m > "$scratch/confirm-a.log"
ZEROS3_DF9_CONFIRMATION="$scratch/confirm-b" ZEROS3_DF9_REVERSE=1 "$scratch/df9.test" \
  -test.v -test.run '^TestDF9PageAwareConfirmation$' -test.timeout=35m > "$scratch/confirm-b.log"
python3 "$df9/receipts.py" --reads "$scratch/confirm-a.log" "$scratch/confirm-b.log"
```

The focused suite checks exhaustive catalogs, cancellation, invalid
dependencies, proof failure, limits, exact reconstruction, transfer
and repair reachability. Build the old single-file reader from
`3078fff` for the prior-reader check. Retrieve the M4 fixtures with
the DF8 confirmation fetcher. Use only those known fixtures for the
native limit regression.

```sh
export ZEROS3_DF9_DEVELOPMENT="$scratch/dev"
export ZEROS3_DF8_CONFIRMATION="$scratch/df8-confirmation"
export ZEROS3_DF8_OLD_READER="$scratch/zeros3-df8"
go test -race -count=1 -v \
  -run '^(TestDF9(ClosureExhaustive|BoundedPublication|SelectedClosureTransfer)|TestDF8NativeDetachedLimits)$' \
  -timeout 7m .
go build -o "$scratch/zeros3" zeros3.go
```

The fixture and lane order commands make new disposable stores.
The store placement receipts include physical file block counts.
The first development receipt was collected before adding traced
reads and the independent CDC-fallback control. Use the final
receipt for monitored phases and exact lane aliases.
