# MA192 reproduction
Reconstruct the selected MA191 source (SHA-256
`a6294a9f85ec17756de1736c75bf58bd82f6d3bb632feeaa3b44458a9b614c7b`)
using the cumulative ledger or this directory's recovery script with the
MA192 active commit. Fix the documented malformed MA152 ledger digest;
the end-to-end reconstruction matches every subsequent source hash.
Apply patches/selected.patch in a separate scratch candidate directory.

For the microbenchmark, use the LR125 minimal Go module and test shim,
MA191/code/ma191_test.go.txt and this directory's ma192_proof_test.go.txt
as Go test files. Compile each engine separately. On ext4, in identical
CPU masks and base/candidate/candidate/base order, run:

```bash
GOMAXPROCS=2 MA191_N=32768 MA191_VARIANT=label ./variant.test -test.v -test.run '^TestMA191SealPanel$'
GOMAXPROCS=2 MA192_N=32768 MA192_VARIANT=label ./variant.test -test.v -test.run '^TestMA192RawProofPanel$'
```

Repeat P4 and row counts 128/4096. Use the frozen DF44 full test
tree for native qualification. Its two DF23 test-only reset helpers
refer to an obsolete cache layout: under their existing lock, clear
remoteReadIndexes.m and set oldest, newest, and used to nil, nil, 0.
This local test shim does not change runtime code. Use the named test
selection in raw/qualification.txt, plus standalone build and vet.
