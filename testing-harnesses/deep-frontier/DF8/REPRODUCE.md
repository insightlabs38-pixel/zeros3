# DF8 reproduction

Use the pinned original upstream bytes. Python's standard-library gzip
decoder provides an independent plaintext digest. Go's optimized
translator independently validates the original compressed output by
whole replay and exactly accounts for every bit.

```sh
df8=testing-harnesses/deep-frontier/DF8
python3 "$df8/fetch.py" development /tmp/df8-dev
GOMAXPROCS=2 ZEROS3_DF8_DEVELOPMENT=/tmp/df8-dev go test -v -count=1 \
  -run '^TestDF8DevelopmentCharacterization$' -timeout 4m .
```

Keep the separate confirmation corpus directory unopened for token
analysis until the comparison is frozen.

Run the [frozen protocol](CONFIRMATION.md) at its recorded candidate
checkpoint to reproduce the independent comparisons. Native
qualification also works from the closing source. The two M4 limits
are regression controls for bounded failure without publication.

```sh
export GOMAXPROCS=2 ZEROS3_DF8_DEVELOPMENT=/tmp/df8-dev
export ZEROS3_DF8_CONFIRMATION=/tmp/df8-confirm-b ZEROS3_DF8_RESERVE=/tmp/df8-reserve-b
export ZEROS3_DF8_OLD_READER=/tmp/zeros3-before-df8
go test -v -count=1 -run '^TestDF8(NativeDetachedCompilerEquivalence|NativeDetachedLimits|CrossBlockSensitivity)$' -timeout 7m .
ZEROS3_DF8_ISOLATE_COLD=1 ZEROS3_DF8_HEAP=1 go test -v -count=1 \
  -run '^TestDF8NativeDetachedReserve$' -timeout 8m .
go test -race -v -count=1 \
  -run '^(TestDF8(ExactTokenFactoring|FixedClosureCut|CatalogRejectsMalformedRecords|NativeDetachedLimits|DetachedTapeExactTransfer)|TestGF7TranslatedControl)$' -timeout 7m .
go build -o /tmp/zeros3-after-df8 zeros3.go
```

Build the previous reader from `e4db1a9` using the same single-file
command. Keep sample error receipts associated with their operation
and lane. The separate memory spot-check sets `ZEROS3_DF8_HEAP=1`.
It uses the warmed Patch control together with the bounded
`cdc|archive|relative-oldest|detached-overlap-shared` lane filter.
