# Reproduce exact MA224 composition
Restore MA221 via [the frozen DF45 audit ledger](../RECENT_DF45.md), as selected.go.
From a read-only copy holding both upstream commits:

```sh
git show 04e574d75f2e31a0f1464b2a0b60e07f5e52aa6a:zeros3.go > df45.go
git show 1c8e7a66fac81a253369c3d376e054fe6765d228:zeros3.go > df46.go
rc=0
git merge-file -p --diff3 -L selected-MA221 -L closed-DF45 -L closed-DF46 \
    selected.go df45.go df46.go > combined.go || rc=$?
test "$rc" = 7
python3 code/resolve.py combined.go resolved.go
gofmt -w resolved.go
sha256sum resolved.go
```

Expected SHA-256: `55d839e3c4cb72c6dc1d4f134e5ced84f2516c42672f7eaf0ff1a38807cd9143`.
Alternatively apply `patch --fuzz=0 -o resolved.go combined.go < patches/merge-resolution.patch`
to the exact combined bytes; it already includes formatting and produces the same hash.
The DF46 test file is stock closed-DF46; the producer guard was not regenerated.

Copy the exact result over `zeros3.go` in an isolated test checkout.
Use Go 1.27, `GOFLAGS='-p=1 -buildvcs=false'`, two CPUs,
`GOMAXPROCS=2 GOGC=73` and an ext4 `TMPDIR`.
```sh
go test -c -o native.test
./native.test -test.v -test.run '^Test(DF45ProducerIdentity|DF46)'
ZEROS3_MAINT_WORKERS=1 ./native.test -test.v -test.run '^TestDF46(ColdCarryTransports|PackLead|ColdLayoutDeterministic|SelectKeep)$'
go test -race -c -o native-race.test
# First receipt used an outer 160-second wall limit. It completed seven
# DF46 cases, but not the last case or the four neighboring regressions.
ZEROS3_MAINT_WORKERS=4 timeout 160 ./native-race.test -test.v -test.timeout=160s \
  -test.run '^Test(DF45ProducerIdentity|DF46.*|DF23DiskCacheRestart|FB11DeltaChangesOnly|Bundle_RoundTripPreservesIdentityAndDeduplicates|ListSmallPagesOverLargeOverlay)$'
# Same binary, resuming only uncovered tests.
ZEROS3_MAINT_WORKERS=4 timeout 135 ./native-race.test -test.v -test.timeout=130s \
  -test.run '^Test(DF46SelectKeep|DF23DiskCacheRestart|FB11DeltaChangesOnly|Bundle_RoundTripPreservesIdentityAndDeduplicates|ListSmallPagesOverLargeOverlay)$'
go build -o combined-bin zeros3.go
go vet zeros3.go
```
