# MA2828: tier-local lists beat hashing in the retirement middle

Direct search, hashing, a one-pass tier-local ID list, and a hybrid
dispatcher all produced the same retirement membership. Four-arm
native comparisons used SHA-shaped IDs and a mostly-hot holdout.

| Pack descriptors / planned targets | Indexed CPU | Grouped CPU | Guarded CPU |
|---|---:|---:|---:|
| 128 / 2 | 8.729× | 1.291× | 0.926× |
| 4,096 / 8 | 2.170× | 0.644× | 0.652× |
| 65,536 mostly hot / 8 | 1.233× | 0.787× | 0.818× |
| 65,536 / 23 | 0.699× | 0.373× | 0.389× |
| 65,536 / 32 | 0.508× | 0.435× | 0.472× |
| 65,536 / 128 | 0.132× | 0.392× | 0.136× |

Grouped preserved near-stock allocation through 23 targets and retained
the saving under tier skew. At 32 targets it was faster and allocated
less than the indexed arm. Keep direct for tiny tasks. Isolate the
simpler grouped patch first; a separate high-target hash branch needs
a live workload showing that its extra complexity matters. These
figures price planning CPU, not the full swap or lock duration.
[Summary](raw/summary.json) · [standalone qualification](../ma2830/PLAN.md).
