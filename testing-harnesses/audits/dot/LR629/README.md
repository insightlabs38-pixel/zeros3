# LR629 — reuse remote recall locality already present in bundles

[Locality-Seeker (2025)](https://doi.org/10.1002/cpe.70446)
uses older versions to improve redundancy detection. The accessible
publisher abstract supports only that high-level result here.
[Residency-aware rewriting (2026)](https://doi.org/10.1016/j.future.2026.108788)
treats within-backup references as a restore-cache locality problem;
the accessible publisher preview is not a complete method read.
[Histore (2026)](https://doi.org/10.32604/cmc.2025.068878)
schedules availability using file access history. It assumes online
restore; ZeroS3 publishes a completed directory, so its early-file
availability metric does not transfer.
[Applying Delta Compression to Packed Datasets](https://ranger.uta.edu/~jiang/publication/Journals/2024/IEEE-TC%28Delta%20Compression%20Yucheng%20Zhang%29.pdf)
explicitly prices extra I/O to fetch reference bodies. The local
hypothesis is narrower: preserve the same packs and offload layout,
but stop paying a request per pack where windows can span members.

Seeded ordinary stores via the project DF38 fixture, managed and
sealed each backup against the signed loopback endpoint, and measured
signed GETs during stock recall. All acknowledged objects then read
back exactly. The model uses actual sidecar ranges, excludes stub
header/index bytes in the baseline and caps each merged window at
4 MiB. Its baseline matches actual byte and GET counts in all lanes.

| Lane | Stock GETs | Model, gap ≤4 KiB | Extra bytes |
| --- | ---: | ---: | ---: |
| 8 packs, 8 objects | 8 | 8 | 0 |
| 8 packs, 2 bundles | 8 | 3 | 6,460 (0.075%) |
| 32 packs, 5 bundles | 32 | 9 | 24,156 (0.073%) |

Zero allowed gap does not coalesce even ordinary adjacent members,
because stock reads omit their separator headers and indexes.
Larger gap allowances yielded no further gains in these fixtures.
Only baseline recall ran in this test. The estimate measures request
and wire-byte opportunity, not observed speedup or a new default.
Next: reconstruct and independently verify packs from real signed
merged reads, including a fragmented survivor and a single-pack
control, before deciding whether restore should use this.
