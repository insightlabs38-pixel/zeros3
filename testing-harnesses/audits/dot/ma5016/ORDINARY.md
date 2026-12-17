# MA5016: ordinary qualification for the exact singleton keep

Pristine DF123/124, one MA5014 producer, no stacked patch. Five ordinary
groups passed (including 13 crash cuts and unchanged/changed/corrupt
replacement controls). 96 genuine ext4 packs, three epoch/reopen cycles:

| Layout | Explicit staging cap | Reported writer bytes | Pack identities and allocation | Pending retire |
|---|---:|---:|---|---:|
| Locality (serve default) | none | 0 | all 96 exact | 0 |
| Locality | 1 MiB | 13,474 | all 96 exact | 0 |
| Digest | none | 13,474 | all 96 exact | 0 |

All 96 signed bodies checked after the final reopen for each arm (288);
deep verification passed. Same genuine initial geometry as the pristine
[MA5004 holdout](../ma5004/RESULTS.md). Source cap remains one; no stage
or free-space budget relaxed. The narrower case reduces reported
pack-staging writes, not claimed CPU or device writes. Race, retire-all,
two Linux builds, and exact inverse are still pending.
