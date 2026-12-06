# LR139: Logical V4 page reuse is not physical extent reuse

**NEGATIVE_WITH_EVIDENCE for portable extent sharing.** Two native
checkpoint sizes, six edit profiles, four exact adjacent generations
each. Each page match was confirmed by full bytes after SHA selection.
Coalesced before testing 4 KiB source-and-destination alignment.

| 16,384 objects, median by profile | Exact old pages | Aligned reusable bytes |
|---|---:|---:|
| Append | 98.9% | 98.2% |
| Scattered | 65.3% | 1.0% |
| Hot first keys | 48.7% | 0.0% |
| Early insert | 0.0% | 0.0% |
| Boundary churn | 0.0% | 0.0% |
| No-op | 99.8% | 99.4% |

The 4,096-object hot case also had 90.9% exact bytes but no jointly
aligned range. On this ext4 mount every one of 20 eligible extent
clones gave ENOTSUP; the remaining 28 had no aligned candidate.

All 576 offline reconstructions (six ordered-pair repetitions of full
write versus copy_file_range) matched the already verified checkpoint
file exactly. Copying reduced userspace written bytes in favorable cases
but changed allocated bytes in zero matched pairs. Durable local copy
timings were mixed: large append 1.11 vs 1.08 ms; large scatter 1.02
vs 1.26 ms. No benefit claimed on cold media, fsync of directory entries
or whole checkpoint build. The separate process cannot reduce page
encoding, and the experiment doesn't claim physical device write counts.

Next audit: test preserving old key cuts within the current V4 format.
Require exact namespace/history after open, bound byte inflation and
test repeated churn. This may improve logical page reuse even where
reflink is unavailable, but by itself cannot earn physical savings.
