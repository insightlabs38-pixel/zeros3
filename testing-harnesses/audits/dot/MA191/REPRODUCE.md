# Reproduce MA191
Use the cumulative engine through MA190, SHA-256
`2ed205c7cf9f4fa07d79e3d4cf9eb8a0d8b2f083221c936cbe43731febe64d19`.
Apply patches/selected.patch to a separate candidate. For minimal tests,
copy LR125 go.mod.txt and put_test.go.txt plus ma191_test.go.txt from this
batch as Go files into both directories. The digest fallback test is
candidate-only. Use freshly generated temp directories on ext4 (hard links).

```bash
GOMAXPROCS=2 GOFLAGS="-p=1 -buildvcs=false" go test -c -o /scratch/variant.test
/scratch/variant.test -test.v -test.run '^TestMA191Retry$'
MA191_N=32768 MA191_VARIANT=base GOMAXPROCS=2 taskset -c 6,7 \
  /scratch/variant.test -test.v -test.run '^TestMA191SealPanel$'
```

Expect the baseline's independent full verification to fail at each of
the three locally injected faults. The candidate must pass them. Repeat
the seal panel at 128 and 4,096 rows and alternate base/candidate/candidate/base.
Copy both tests to the frozen native test tree; run the focused race
suite under raw/qualification.txt. Standalone checks build and vet
zeros3.go without any test shim.
