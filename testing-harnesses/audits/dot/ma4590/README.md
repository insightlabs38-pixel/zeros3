# MA4590: combined backup patch on pristine DF119/120

One producer stamp combines qualified sparse-copy scratch (MA4564),
bounded directory enumeration (MA4580), and independent ownership
of inventory paths (MA4588). It preserves the on-disk inventory,
all existing SHA and full remote proof checks, nested fsync order,
and rename/publication boundaries. It does not include the speculative
registry, protocol, parity, or new verification candidates.

On the exact current owner, all 18 affected DF119/120 groups and
the independent mixed packed backup holdout passed ordinary/race.
The holdout retained the exact signed reads and remote proof bytes.
Exact forward/inverse patches and Linux amd64/arm64 build receipts
are recorded. Do not add together the constituent allocation effects
or infer deployment latency, ext4 write saving, or a full-suite pass.
