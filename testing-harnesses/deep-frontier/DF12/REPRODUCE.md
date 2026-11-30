# Reproduce DF12

Use Go as pinned by the repository and a Linux filesystem that reports
physical allocation through stat block counts. The recorded filesystem
was a 4 KiB allocation overlay on Linux amd64. Keep other service
workloads out of the process and use two Go processors for comparability.

```sh
df=testing-harnesses/deep-frontier/DF12
scratch=/tmp/zeros3-df12
mkdir -p "$scratch"
python3 "$df/fetch.py" "$scratch/a"
python3 "$df/fetch.py" "$scratch/b" --reverse
export GOMAXPROCS=2
go test -c -o "$scratch/df12.test" .
ZEROS3_DF12_CONFIRM="$scratch/a" "$scratch/df12.test" -test.v -test.run '^TestDF12Confirmation$' -test.timeout=24m > "$scratch/a.log"
ZEROS3_DF12_CONFIRM="$scratch/b" ZEROS3_DF12_REVERSE=1 "$scratch/df12.test" -test.v -test.run '^TestDF12Confirmation$' -test.timeout=24m > "$scratch/b.log"
python3 "$df/summarize.py" "$scratch/a.log" "$scratch/b.log"
```

The ELF inputs are extracted from Debian packages without execution.
Gzip-to-tar extraction preserves every original uncompressed tar byte.
The MDN JSON input is the exact published package member. The compressed
M4 arm uses the original gzip wire bytes.

Use the extracted DF0 Lua tar releases 5.4.6, 5.4.7 and 5.4.8 as the
development corpus. Set `ZEROS3_DF12_DEVELOPMENT` to that directory.
The same development run constructs the seeded insertion, edit, move,
periodic and unrelated controls in memory.

```sh
go test -v -count=1 -run '^TestDF12Development$' -timeout 8m .
go test -race -v -count=1 -run '^TestDF12(ClosureOracle|LandmarkNeighborhood|TreeRangeDisjointDamage|NativeTreeClosure)$' -timeout 5m .
go build -o "$scratch/zeros3" zeros3.go
```

The summary covers two independently fetched input sets. Warm latencies
come from the second, reverse-order pass within each lane after the
history's records were warmed by the first pass. Mixed-class CPU is
total process CPU divided by those signed samples. Each recorded cold
case separately drops live payload pages and reopens the store before a
signed request. Cold cells containing a single sample are mechanism
checks and carry no tail-latency claim. Exact request verification,
page residency, selected fetches, peak sampled heap, stage writes,
proof, and pack accounting are in raw logs.

Use the matched read-path control to compare native fallback and subtree
descent on the same Lua tree. The catalog inventory isolates content and
recipe bytes from an independently priced record model.

```sh
go test -v -count=1 -run '^TestDF12RangePathCost$' -timeout 3m .
ZEROS3_DF12_CONFIRM="$scratch/a" go test -v -count=1 -run '^TestDF12CatalogInventory$' -timeout 5m .
```

The archived first confirmation used the original 75 s mixed-optimizer
harness limit. The completed first-run retry used the same native policy
with the extended test deadline, as did the reverse-order run.
