# MA2929 · Qualified direct authority listing on DF91

Count the output roster under the same refreshed group snapshot,
then allocate it once and collect only live digests. The old two
temporary maps are redundant: a deciding location (even a tomb)
shadows a loose record, and the group index has one location per
digest. Sorting, refresh errors, and legacy validation are unchanged.

[MA2926](../ma2926/README.md) measured 89–92% fewer allocated bytes
and 47–52% less CPU in the listing component across grouped-only,
mixed and tomb-heavy 24,000-record ext4 workloads. This is not a
full Verify/GC or Repack speedup.

The standalone patch against original DF91 passed 11 normal and
11 race groups and both Linux builds. Each native phase checked an
independently derived sorted roster, a truly shadowed loose record,
an unchanged physical tree, and 144 exact signed responses. The
producer stamp is regenerated for this standalone variant. Do not
stack source stamps; compose and revalidate from the pinned base.
Reproduce with `bash ma2929/run.sh`.
