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
