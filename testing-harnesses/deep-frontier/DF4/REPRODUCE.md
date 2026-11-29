# DF4 reproduction

Use the libevent development fixture already registered for DF3, with the
exact filenames used by `TestDF4ShiftPanel`. Set `ZEROS3_DF4_DEVELOPMENT` to
the fixture directory.

```sh
GOMAXPROCS=2 go test -v -count=1 -timeout 12m \
  -run '^TestDF4ShiftPanel$/^8$/^round-1$/^(baseline|merge|lru|two-hit|rent)$' . \
  > df4-overlay-dev.log 2>&1
sed -nE '/^(DF3OPT|DF4SERVICE|DF4ADMISSION) /p' df4-overlay-dev.log
go test -count=1 -run '^(TestDF4HindsightOracle|TestDFSat)' .
```

`results/libevent-first-8.log` preserves the optimizer, service and admission
receipts. The receipt prefixes retain the native producer and schema.

For the current development driver, retain the same development directory
and build once before timed execution to avoid build contention.

```sh
GOMAXPROCS=2 go test -c -o /tmp/zeros3-df4.test .
GOMAXPROCS=2 /tmp/zeros3-df4.test -test.v -test.timeout=4m \
  -test.run '^TestDF4TransitionCosts$'
GOMAXPROCS=2 ZEROS3_DF4_REQUESTS=896 /tmp/zeros3-df4.test -test.v \
  -test.timeout=8m \
  -test.run '^TestDF4ShiftPanel$/^(8|32)$/^round-1$/^(lru|lru-ranges|fixed-hot|merge|two-hit|rent)$'
```

See `DEVELOPMENT.md` for the earlier 896-request schema and sampling changes.
The gzip receipt contains prefixed JSON records, one per line. The native
migration receipt includes raw latency samples, optimizer outputs and the
sensitivity model. The fixture fetch script hashes the wire archives prior
to moving them into the destination.

The lifecycle comparison uses the registered libevent release directory.

```sh
GOMAXPROCS=2 /tmp/zeros3-df4.test -test.v -test.timeout=4m \
  -test.run '^TestDF4DeferredFinalization$'
GOMAXPROCS=2 /tmp/zeros3-df4.test -test.v -test.timeout=3m \
  -test.run '^TestAuthorityCrashMatrix$/^revert$'
go build -o /tmp/zeros3 zeros3.go
GOMAXPROCS=2 go test -race -count=1 -timeout 3m \
  -run '^(TestDF4(RangeReuseTracksSignedRevision|OverlayChargePinnedReader|VerifiedTierLimits|HindsightOracle)|TestDFSat.*|TestE2E_FullLifecycle)$' .
```

Use `collect.py` to convert the raw prefixed JSON into a per-request-class
CSV. It keeps each family, run, client level and phase as a distinct group.

```sh
df4=testing-harnesses/deep-frontier/DF4
python3 "$df4/collect.py" "$df4"/results/confirmation-{a,b}.jsonl.gz > df4-confirmation.csv
```

For the callable implementation check, use the second verified fixture
copy and an otherwise idle machine.

```sh
GOMAXPROCS=2 ZEROS3_DF4_CONFIRMATION=/tmp/zeros3-df4-confirm-b \
  ZEROS3_DF4_NATIVE_CHECK=1 ZEROS3_DF4_REVERSE=1 /tmp/zeros3-df4.test \
  -test.v -test.timeout=8m \
  -test.run '^TestDF4Confirmation$/^(libuv|ninja)$/^(8|32)$'
```
