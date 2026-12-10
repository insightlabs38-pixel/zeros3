# MA849: natural Git release holdouts preserved the hot/cold split
Nine commit-pinned upstream snapshots from curl, jq and nginx. Only unmodified release blobs were packed; exact content was deduplicated and normalized paths retained. Official Git strict verification passed all six OFS/REF packs (**152, 506 and 4,253 objects**, **0.31–4.09 MB**). Native construction/proof and **17,280 exact 4 KiB reads** passed. The timed test price still applies to an isolated span plan, not a deployed backend.

| 2 MiB memory cap | Sized span / whole-cache source bytes | Paired CPU | Paired wall | Allocated bytes |
|---|---:|---:|---:|---:|
| Uniform, six packs | .011 | .010 | .009 | .009 |
| 82% hot jq | .053 | .044 | .044 | .042 |
| Only warmed jq | 8.755 | 3.753 | 3.661 | 2.045 |

The largest curl packs cannot enter the incumbent's half-cap rule at 2 MiB; frequent full cold replays explain most of the large uniform gap. jq and nginx **can** be admitted at that cap; the whole-cache arm logged 86, 168 and 191 hits. The one-object negative control reproduces. At 512 KiB even these jq packs exceed the cap's 256 KiB admission threshold, so that lane is not a fair test of alternative whole admission. The compact derived structures peaked at 580 kB vs 1.94 MB for the uniform incumbent at 2 MiB.
[Archive receipts](raw/acquire.log), [official Git pack receipts](raw/fixtures.log), [paired summary](raw/summary.txt), and [native logs](raw/oracle.log). No production or proof-policy change.
