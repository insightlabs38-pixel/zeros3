# MA2842: a shorter raw header saves real blocks, not consistently CPU

The synced lab file with a 12-byte record header and a 40-byte index
preserved every payload, full digest, and complete existing 8-byte
record anchor. Raw codec and logical length were implicit only after
proof. The transient footer is deliberately not a valid ZeroS3 pack.

| Native raw fixture | Stock disk bytes | Raw40 disk bytes | Raw12 + Raw40 disk bytes |
|---|---:|---:|---:|
| 4,096 archive slices | 544,768 | 495,616 (−9.0%) | 479,232 (−12.0%) |
| 53,567 small-object rows | 11,329,536 | 10,686,464 (−5.7%) | 10,473,472 (−7.6%) |

All 294,912 sampled records matched header and logical digest proofs.
The short-header candidate's CPU was 1.172× and 1.037× stock; wall
results went in opposite directions on the two packs. Preserve the
physical result, not a serving-speed or migration recommendation.
[Evidence](raw/summary.json).
