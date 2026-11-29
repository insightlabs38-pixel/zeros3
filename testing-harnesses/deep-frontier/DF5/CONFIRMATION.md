# DF5 confirmation protocol

Use libexpat and libarchive independently with the pinned upstream downloads.
The compiled representations are native fixed-candidate bit patch,
distance-corrected DEFLATE translation and relative DEFLATE translation.
Use existing build, immutable staging, proof and publication paths.
Record a compiler refusal and preserve that lane's scope. The experiment
does not optimize compression on these releases.

A snapshot pins the basis through namespace pruning, then expires after
compiled publication. Compact the resulting authoritative closure and
relocate a physical pack when eligible. A fresh isolated store is used for
each peer and arm. Reopen after each injected loss and after repair. Test a
missing representation root and a corrupt stored basis. A homogeneous
exact CDC peer and a peer of the same compiled closure are independent
source configurations for each mode.

Compare the incumbent against both digest-first scoped recovery and
structural-fault-first scoped recovery. Whole logical bytes, deep
verification, physical digest recovery, preserved generation, transfer
payload and store changes have separate receipts. Report eligible compilers
and every arm. Require exact signed output and clean reopened verification
for the two scoped arms. Retain the incumbent's honest failures. Run on
two independent verified downloads, reversing lane order on the second.
The native implementation and protocol were committed before opening
the files for timing or compilation.

```sh
df5=testing-harnesses/deep-frontier/DF5
bash "$df5/fetch-confirmation.sh" /tmp/zeros3-df5-confirm-a
bash "$df5/fetch-confirmation.sh" /tmp/zeros3-df5-confirm-b
GOMAXPROCS=2 go test -c -o /tmp/zeros3-df5.test .
GOMAXPROCS=2 ZEROS3_DF5_CONFIRMATION=/tmp/zeros3-df5-confirm-a \
  /tmp/zeros3-df5.test -test.v -test.run '^TestDF5AuthenticConfirmation$' -test.timeout=10m
GOMAXPROCS=2 ZEROS3_DF5_CONFIRMATION=/tmp/zeros3-df5-confirm-b ZEROS3_DF5_REVERSE=1 \
  /tmp/zeros3-df5.test -test.v -test.run '^TestDF5AuthenticConfirmation$' -test.timeout=10m
```
