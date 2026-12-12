# MA2197: Wide native-index concurrent miss holdout

Same trial design as MA2194, but actual offloaded indexes reach 34,096 bytes across eight packs from eight 12 MiB inputs. Two visible objects, two-key spread control, 4,704 timed signed 4 KiB ranges exact, origin GET bytes zero. The test confirms the measured ranges touch indexes above 16 KiB.

| Keys | Clients | Total opens stock / shared | Paired index bytes / wall ratios |
|---|---:|---:|---:|
| same | 1 | 56 / 56 | 1.000 / 0.989 |
| same | 4 | 92 / 56 | 0.571 / 0.924 |
| same | 16 | 79 / 56 | 0.705 / 0.944 |
| spread | 1 | 56 / 56 | 1.000 / 0.918 |
| spread | 4 | 142 / 112 | 0.774 / 0.929 |
| spread | 16 | 137 / 112 | 0.827 / 0.936 |

Local index byte work is reliably lower across concurrent lanes (7/7 each), unlike single-client. Wall improved in most paired concurrent lanes, but the one-client spread control varied similarly with no work difference. Preserve experimental code; this is not a blanket tail-latency or production-policy recommendation.
