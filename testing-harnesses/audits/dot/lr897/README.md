# LR897: Guarded pin stripes transfer to real append-log bytes

Materialize the pinned [Go checksum log prefixes](../lr896/README.md)
as 18 genuine durable ZeroS3 pins. Two repetitions of stock,
single-slot, eight-slot, guarded and duplicate stock in both orders
and capacities gave 80 exact receipts in normal/race. Every body
still passed its independent complete SHA proof.

| Native fixture | Serial / fixed eight-slot / guarded storage calls |
| --- | ---: |
| Cohort order, 128 KiB | 195 / 49 / 49 |
| Digest order, 128 KiB | 195 / 98 / 98 |
| Cohort order, 1 MiB | 49 / 49 / 49 |
| Digest order, 1 MiB | 68 / 84 / 68 |

The small-pool digest-order win does not need privileged path order.
On known cohorts, the 128 KiB guard allocated 1.88 vs 8.67 MB
serial in normal measurements. At 1 MiB the guard excludes
these small enough pins and prevents the fixed-width regression.
The observation is conditional on append alignment: exact curl
release archives and changing members did not offer comparable
reuse in [LR895](../lr895/README.md).

These are actual calls into the storage reader, not physical media
or provider bytes. Prefix objects are assembled from real provider
log records; they are not a production workload sample. The
guard is promising for a bounded experimental flat-pin mode, not
for default adoption or use on windowed/delta bodies.
