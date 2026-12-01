# Reproduce DF14

Use Linux, pinned Go and two Go processors. Supply the DF12 MDN JSON
fixtures via `ZEROS3_DF14_MDN`, and DF0 Lua gzip files through
`ZEROS3_DF10_DF0`. The generated scale uses actual sealed packs
with tiny deterministic payloads. Keep it separate from the
independent authentic object panels.

```sh
df=testing-harnesses/deep-frontier/DF14
work=/tmp/zeros3-df14
mkdir -p "$work"
python3 "$df/fetch.py" "$work/a"
python3 "$df/fetch.py" "$work/b" --reverse
export GOMAXPROCS=2
go test -c -o "$work/df14.test" .
ZEROS3_DF14_SCALE=1 "$work/df14.test" -test.v -test.run '^TestDF14(Scale|UpdateLifecycle)$' -test.timeout=12m
"$work/df14.test" -test.v -test.run '^TestDF14(Inventory|Alternatives|MDNOpportunity|NamespaceAccounting)$' -test.timeout=12m
ZEROS3_DF14_CONFIRM="$work/a" "$work/df14.test" -test.v -test.run '^TestDF14Confirmation$' -test.timeout=13m
ZEROS3_DF14_CONFIRM="$work/b" ZEROS3_DF14_REVERSE=1 "$work/df14.test" -test.v -test.run '^TestDF14Confirmation$' -test.timeout=13m

git show 63a69c7:zeros3.go > "$work/old.go"
go build -o "$work/zeros3-df13" "$work/old.go"
ZEROS3_DF14_OLD="$work/zeros3-df13" go test -race -count=1 -v -run '^(TestDF14(Ordinal.*|NativeGC|UpdateLifecycle|NamespaceAccounting)|TestFB06(GenerationRoundTripAndFallback|TagLevelCollisionAndReadFailure)|TestAuthorityNativeClosureTransferAndInterruption)$' -timeout 9m .
go test -run '^$' -fuzz '^FuzzDF14OrdinalFile$' -fuzztime=3s -parallel=2 .
go build -o "$work/zeros3" zeros3.go
```

The adopted opt-in builds offline with
`zeros3 locator-build -store DIR -ordinals` and opens with
`zeros3 serve -store DIR -locator-ordinals`. `-run-records`
on the builder controls its sort working set. Without the profile
flags, the store uses the existing native lookup. Publication
does not upgrade the store format. Delete an unused sidecar only
while the store is offline.

The signed panels use identical pack payloads and access settings
across three profiles. Metadata-scale cold latency uses one cache
eviction before each independently recorded 384-query batch. Some
pages can warm within the batch. Native cold requests use one
advised eviction per class. Raw receipts capture measured residency,
payload and metadata I/O separately where traced, time, allocation,
concurrent native batch checks and exact request checks.
