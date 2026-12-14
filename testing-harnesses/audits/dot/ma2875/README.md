# MA2875 — Source-stamped dense locator reservation, without workers

Reserve the exact number of already validated covered descriptors
before assigning pack ordinals in opened-run order. The dense
native fixture directly checked that final descriptor capacity
equals its row count and no inventory was lost; no sparse or
empty alternate route was added.

All nine focused groups passed normally and under race. The clean
candidate produced the exact physical pack tree and 72 exact signed
ranges in each run, passed producer identity and both Linux builds,
and both patches reapplied with zero fuzz to the same engine blob.
[MA2873](../ma2873/README.md) measured 6.5% less whole-reopen allocation
at the default native million-record case; CPU was near parity.

[Full combined patch against the research pin](sealed-dense-locator-with-reserve.patch)
or [incremental patch against exact MA2864](sealed-incremental-dense-reserve.patch).
Use one path, not both. [Byte proof](raw/byte-proof.txt) ·
[Builds](raw/build-artifacts.txt).
