# Reproduce MA188
Follow LR125 to build immutable fixtures. Use two isolated Go source dirs
with the selected engine through MA187. Apply patches/selected.patch to one.
For standalone microbenches, use LR125's go.mod.txt, put_test.go.txt and copy
code/ma188_open_test.go.txt as ma188_open_test.go into each directory.

```bash
# Build each test binary with GOMAXPROCS=2; then run both on the same CPU mask.
GOFLAGS="-p=1 -buildvcs=false" go test -c -o /scratch/base.test
# Repeat from patched tree with /scratch/candidate.test.
export ZEROS3_LOCATOR_RESIDENT=0 GOMAXPROCS=4 MA188_REPEAT=5 MA188_COLD=0
export MA188_ROOT=/scratch/fixture-4096x8 MA188_N=4096
for round in {1..5}; do
  for label in b0 c0 c1 b1; do
    bin=base; [[ "$label" == c* ]] && bin=candidate
    MA188_VARIANT="$label" taskset -c 4,5,6,7 /scratch/"$bin".test \
      -test.v -test.run '^TestMA188OpenPanel$'
  done
done
```

Repeat P2 on two available cores; use MA188_COLD=1 for per-file eviction
advice. Native checks use the frozen full Go test tree plus the copied
ma188_scratch_test.go. Do not add the minimal PutObject test shim to that tree.

```bash
pat='Test(MA188WorkerScratch|FB03_LocOpen(Equivalence|Allocs)|DF21LocatorRuns(Differential|StalePack|Lifecycle)|DF22Remote(OffloadReadRecallCollect|RangeFaults)|PackCompression_(InvalidRecordLengthsRejectedAtOpen|RecordIndexCodecDisagreement)|DirectPack_ManyPublishedPacksKeepLocatorBounded)$'
go test -count=1 -race -timeout 5m -run "$pat" .
go build zeros3.go
go vet zeros3.go
```
