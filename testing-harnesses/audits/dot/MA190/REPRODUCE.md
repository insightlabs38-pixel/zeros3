# Reproduce MA190
Start with the cumulative engine through MA189 with SHA-256
`8c1cea83e1d1353b6cad27ea7dad79ebdcddbfcbf2b4ab6a295dbc36e858882e`.
Apply the patch only in a separate candidate work folder. Use the MA188
OpenStore harness and LR125 minimal test shim and go.mod for both binaries.
Copy code/ma190_test.go.txt and code/ma190_native_proof_test.go.txt as Go
test files. Generate the native duplicate-heavy dataset with MA189's
dup_fixture_test.go.txt; create sparse-repeat controls with LR125.

```bash
export ZEROS3_LOCATOR_RESIDENT=0 GOMAXPROCS=4
export MA188_ROOT=/scratch/duplicate-fixture MA188_N=256 MA188_REPEAT=4 MA188_COLD=0
# Build base.test and candidate.test first in separate source trees.
for rep in 1 2 3; do
  for label in b0 c0 c1 b1; do
    mode=base; [[ "$label" == c* ]] && mode=candidate
    MA188_VARIANT="$label" taskset -c 4,5,6,7 /scratch/"$mode".test \
      -test.v -test.run '^TestMA188OpenPanel$'
  done
done
MA190_NATIVE="$MA188_ROOT" ./candidate.test -test.v -test.run '^TestMA190NativeProof$'
MA190_SCALE=1 MA190_N=1048576 MA190_DENSITY=37 ./candidate.test -test.v -test.run '^TestMA190Scale$'
```

Copy the MA189 canonical sort test and MA190 exact census test into the
frozen full native checkout (no shim). Use the focused GOFLAGS `-p=1 -buildvcs=false`
test build with race and the regex in raw/qualification.txt; standalone build
and vet use zeros3.go alone. Receipts contain the per-variant timings.
