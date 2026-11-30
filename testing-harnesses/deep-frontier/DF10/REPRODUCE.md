# Reproduce DF10

Use Linux amd64. The measured host used Go 1.27 and two available
CPUs. Download original bytes and independently verify gzip data.

```sh
df=testing-harnesses/deep-frontier/DF10
scratch=/tmp/zeros3-df10
mkdir -p "$scratch"
python3 "$df/fetch.py" confirmation "$scratch/a"
python3 "$df/fetch.py" confirmation "$scratch/b" --reverse
python3 "$df/fetch.py" large "$scratch/a"
git show eb68d69:zeros3.go > "$scratch/zeros3-df9.go"
export GOMAXPROCS=2 ZEROS3_DF10_OLD="$scratch/zeros3-df9"
go build -o "$ZEROS3_DF10_OLD" "$scratch/zeros3-df9.go"
go test -c -o "$scratch/df10.test" .
ZEROS3_DF10_CONFIRM="$scratch/a" "$scratch/df10.test" \
  -test.v -test.run '^TestDF10Confirmation$' -test.timeout=20m > "$scratch/a.log"
ZEROS3_DF10_CONFIRM="$scratch/b" ZEROS3_DF10_REVERSE=1 "$scratch/df10.test" \
  -test.v -test.run '^TestDF10Confirmation$' -test.timeout=20m > "$scratch/b.log"
python3 "$df/summarize.py" "$scratch/a.log" "$scratch/b.log"
```

Use the [DF0 fixture fetcher](../DF0/fetch.py) for the
`ZEROS3_DF10_DF0` directory and the [DF9 fetcher](../DF9/fetch.py)
for the `ZEROS3_DF10_DF9` libiconv controls. Set
`ZEROS3_DF10_PROFILES` to a disposable directory for CPU profiles.
The exploratory ancestor `f74e2a6` keeps native comparison modes
for the prefix map, shared index, GF7 refills and transition
tables. The held-out protocol uses the closing native implementation.

```sh
export ZEROS3_DF10_CONFIRM="$scratch/a"
go test -v -count=1 -race \
  -run '^TestDF10(ExactChainDifferential|ArchiveUnitFailure|LargeStreamingControl)$' -timeout 8m .
go test -v -count=1 -race -run '^TestDF10ArchiveSparseGeometry$/^lua$' -timeout 6m .
go test -count=1 -run '^$' -fuzz '^FuzzDF10BucketReplay$' -fuzztime 20s -parallel 2 .
go build -o "$scratch/zeros3" zeros3.go
```

For the follow-up CPU attribution use the same development
libiconv fixture and archived native archive policy.

```sh
ZEROS3_ARCHIVE_BUCKET_REPLAY=1 ZEROS3_DF10_PROFILES="$scratch/optimized" \
  "$scratch/df10.test" -test.v -test.run '^TestDF10IncumbentProfile$/^libiconv$/^archive$'
go tool pprof -top "$scratch/df10.test" "$scratch/optimized/libiconv-archive-whole.cpu"
go test -v -count=1 -run '^TestDF10ExplicitArchiveHeaders$' -timeout 8m .
```
