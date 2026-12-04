# Reproduce LR1

Use Go 1.27.0. Set `d` to an absolute scratch parent and `a` to this evidence directory. Start with a disposable detached checkout at `48f26a382e7d17e25d8c103a8df2f68284f38b4a` in `$d/exp`. Keep evidence outside it. The probe repeats the pinned source file to 8 MiB; it does not require new network data. Other lanes synthesize fixed-PCG bytes and zeros. The PDF need not be downloaded to reproduce the code tests.

```bash
cd "$d/exp"
git show HEAD:zeros3.go > "$d/lr-source.go.txt"
export ZEROS3_LR_SOURCE="$d/lr-source.go.txt"
cp "$a/code/lr1_screen_test.go" ./lr1_probe_test.go
go test -c -o "$d/lr1-base.test" .
for v in paired grouped; do
  git show HEAD:zeros3.go > zeros3.go
  suffix="$v"; [ "$v" != paired ] || suffix=paired-screen
  git apply --check "$a/patches/lr1-$suffix.patch"
  git apply "$a/patches/lr1-$suffix.patch"
  go test -c -o "$d/lr1-$v.test" .
done
bash "$a/code/ab.sh" "$d" "$d/lr1-screen.txt"
cp "$a/code/lr1_probe_test.go" ./lr1_probe_test.go
git show HEAD:zeros3.go > zeros3.go
go test -c -o "$d/lr1-base.test" .
git apply --check "$a/patches/lr1-paired-final.patch"
git apply "$a/patches/lr1-paired-final.patch"
git diff -- zeros3.go | cmp - "$a/patches/lr1-paired-final.patch"
go test -c -o "$d/lr1-paired-final.test" .
go build -o "$d/lr1-paired-final-engine" zeros3.go
go vet zeros3.go
for v in base paired-final; do
  GOMAXPROCS=2 "$d/lr1-$v.test" -test.v -test.run '^Test(LR1ExactBoundaries|CDC_|Sync_CDCEquivalenceWithOrdinaryPut)' -test.timeout 90s
done
bash "$a/code/final_ab.sh" "$d" "$d/lr1-confirm.txt"
```

The first screen rotates three candidates over six rounds. The final validation alternates two compiled executables over eight rounds and uses single-CPU affinity when CPU 2 is available. Affinity replaces cross-machine inference, not noise reporting. Both use synthetic streams plus the same pinned source. Repeat ingest is native `ingestStream` into a prewarmed temporary store, not signed S3 and not a first uncached upload. Boundary tests compare the final full rolling hash as well as its cut index; earlier production CDC and protocol equivalence tests are retained.

Refresh the generated source map at integration; it is intentionally not part of the measured scan diff.

Optional diagnostic profile (run separately from timing, with the Go build cache in writable scratch):
```bash
export GOMAXPROCS=1 GOCACHE="$d/cache"
for v in base paired-final; do
  "$d/lr1-$v.test" -test.run '^$' -test.bench '^BenchmarkLR1RepeatIngest/^source8m$' -test.benchtime 2s -test.cpuprofile "$d/$v.prof"
  go tool pprof -top -nodecount 18 "$d/lr1-$v.test" "$d/$v.prof"
done
```
