# MA4298: actual root-cache heap separates natural and modeled shapes

Same wire roots, unchanged 6× serialized charge, and forced dense
vs packed derived offsets. Same admission, hit counts, root identities
and stale-file signature behavior. Native ordinary/race controls
cover replicated real opaque Parquet roots and three deliberately
descriptor-heavy modeled populations. Ordinary retention is measured
after GC with the same live wire baseline.

| Population | Resident roots at 96 MiB charge budget | Dense → packed retained heap |
|---|---:|---:|
| Real opaque Parquet root, replicated 72 times | 72 → 72 | 147,632 → 147,632 B |
| Modeled 32 refs per descriptor | 64 → 64 | 431,536 → 394,672 B |
| Modeled 768 refs per descriptor | 48 → 48 | 6,804,384 → 6,165,424 B |
| Modeled 8,192 refs per descriptor | 14 → 14 | 20,658,576 → 18,823,560 B |

The large modeled panel saved 1.84 MB retained at existing budget
while charged size remained 96.37 MB. Holding all 24 at a larger
budget saved 3.15 MB. The real fixture saved **nothing** because its
descriptors stayed below MA4290's packing threshold.

No cache hit gain and no measured endpoint timing. MA4290's isolated
lookup penalty remains. Keep it held absent evidence that large
descriptor populations are common. Report nominal charge, retained
bytes and cache-hit behavior separately rather than lowering cache
prices or changing policy from these fixtures alone.
