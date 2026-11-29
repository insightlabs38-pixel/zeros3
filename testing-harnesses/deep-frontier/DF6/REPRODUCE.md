# DF6 reproduction

The [manifest](fixtures.tsv) pins original public Arch Linux Archive
package streams. Place them under the named split and family directories
without re-encoding. This first probe uses reference Zstandard CLI 1.5.7.

```sh
GOMAXPROCS=2 ZEROS3_DF6_DEVELOPMENT=/path/to/dev go test -v -count=1 \
  -run '^TestDF6NativeParsePanel$' -timeout 5m .
```

The wide diagnostic analysis bounds emitted plaintext. The test-level
projection and standalone layout readouts are development observations.
The main native intake retains the original size and window limits.

Run the [frozen independent panel](CONFIRMATION.md) from a clean test
binary. The narrow wrapper control serves the same native bodies with and
without exact restoration of the original header. It uses the development
history and signed requests with exact expectations for each arm.

```sh
GOMAXPROCS=2 ZEROS3_DF6_DEVELOPMENT=/path/to/dev go test -v -count=1 \
  -run '^TestDF6(UnwrappedProjectionControl|ProjectedOptimizerEligibility)$' -timeout 5m .
```

For the previous-reader test, compile the single-file engine at `64fbd99`
and set `ZEROS3_DF6_OLD_READER` to its executable. Use the pinned development
directory for the compatibility test. These are focused tests for the
new admission boundary, entropy-state refusal and existing-format contract.

```sh
GOMAXPROCS=2 ZEROS3_DF6_DEVELOPMENT=/path/to/dev \
  ZEROS3_DF6_OLD_READER=/path/to/previous-reader go test -race -v -count=1 \
  -run '^(TestDF6(WindowProjectionBounds|ProjectedEntropyRefusal|ProjectedOldReader)|TestRepStructuredZstd(WindowBeforeAllocation|AdmissionBounds))$' -timeout 4m .
go build -o /tmp/zeros3-df6 zeros3.go
```
