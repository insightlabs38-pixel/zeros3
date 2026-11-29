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
