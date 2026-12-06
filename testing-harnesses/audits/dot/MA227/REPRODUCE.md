# Reproduce MA227

Start at MA226 `88a1744cae3ea49d426101377a77da406b95649d202eec5db54da6d27dbceec0`,
with unchanged closed-DF46 tests. Use Go 1.27, ext4 TMPDIR, two isolated
CPUs, GOMAXPROCS=2, GOGC=73 and GOFLAGS='-p=1 -buildvcs=false'.
Save code/*.go.txt as _test.go files in the corresponding scratch roots.

The analysis checkout uses [paged-proof-lab.patch](patches/paged-proof-lab.patch)
with two aliases of stock and the unguarded alternative. Exercise:
```sh
go test -v -count=1 -run '^TestMA227(PagedPublication|WarmHoldout)$' \
  zeros3.go ma227_paged_test.go ma227_confirm_test.go
go test -c -o steady.test zeros3.go ma227_paged_test.go \
  ma227_confirm_test.go ma227_steady_test.go
for seq in '0 1 2' '1 2 0' '2 0 1'; do
  for mode in $seq; do
    MA227_STEADY_MODE=$mode ./steady.test -test.v -test.run '^TestMA227SteadyProcess$'
  done
done
```

In a distinct pristine MA226 checkout apply only selected.patch with
zero fuzz. That patch has no lab mode, and the proof changes only the
existing paged path on sufficiently large descriptors.
```sh
go test -v -count=1 -run '^(TestMA227ExactGateAndFallback|TestDF45ProducerIdentity|TestFB11Snapshot.*|TestFB11DeltaChangesOnly|TestRepBundleBackfillFullDeltaAndReuse|TestBundle_RoundTripPreservesIdentityAndDeduplicates)$'
go test -race -v -count=1 -run '^(TestMA227ExactGateAndFallback|TestFB11Snapshot(PagesAndPortableCompatibility|PageSweepRandomized|PageIndexGolden|DeltaGolden)|TestFB11DeltaChangesOnly|TestRepBundleBackfillFullDeltaAndReuse|TestBundle_RoundTripPreservesIdentityAndDeduplicates)$'
go build zeros3.go
go vet zeros3.go
```
The initial fixture refused to decode prior to adding the requisite
existing page-format marker, exactly as stock should. The failed
fixture receipt is preserved and excluded from comparisons.
