# MA4104: the Pythia footprint growth is not a mixed-read tradeoff

Same three real Pythia F32 snapshots, approximately 768 KiB per
snapshot. Mixed, archive, mixed joint-placement, and mixed without
deltas all select the same two depth-zero rep-model transitions.
The native authority records identify kind 8 with no body bases,
no delta, and no ZN7 candidate. Disabling representations restores
the CDC physical result. Smol and OLMo select none across these lanes.

| Pythia lane | Modeled current → planned bytes | Ext4 allocated after reclaim |
|---|---:|---:|
| CDC only | not run | 1,445,888 B |
| Mixed | 1,436,700 → 1,227,251 B | 2,076,672 B |
| Archive | 1,436,700 → 1,227,251 B | 2,076,672 B |
| Joint placement | 1,436,700 → 1,227,251 B | 2,076,672 B |
| Mixed without rep | 1,436,700 → 1,436,700 B | 1,445,888 B |
| Mixed without delta | 1,436,700 → 1,227,251 B | 2,076,672 B |

The estimate falls 14.6%, while allocated bytes rise 43.6%. Archive
also selects it with zero read weights; modeled sparse and whole times
actually rise in mixed. This is not evidence for a deliberate read-cost
tradeoff. Of the 630,784 B physical growth, 626,688 B are pack blocks and
4,096 B are the body file. Pack file lengths rise 620,952 B, so ext4
rounding alone cannot explain it. Joint placement quotes 1,233,584 B
for the chosen layout but makes the same two choices.

Ordinary and race matched physical counts and exact signed current
and verified archived bytes. Neither identifies which digests cause the
difference; [MA4130](../ma4130/PLAN.md) traces marked state, ownership,
physical codec and old/new record identity after each lifecycle stage.
Do not infer a general regression or change optimizer defaults yet.
