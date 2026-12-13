# MA2848: an exact prefilter for wide duplicate-pack lookup

The signature column uses eight allocated bytes per descriptor and
always checks a signature hit against the entire ID, tier and retired
bit. Stock, signatures and an exact map agreed on every query,
including an older retired descriptor with a surviving duplicate and
the same ID in another tier.

| Shaped descriptors | Signature query CPU | Exact map query CPU |
|---|---:|---:|
| 256 / mixed | 0.455× | 0.145× |
| 4,096 / mixed | 0.402× | 0.013× |
| 65,536 / mostly hits | 0.232× | 0.002× |
| 65,536 / mostly misses | 0.209× | 0.001× |
| 65,536 / mixed | 0.185× | 0.001× |

Every signature and map CPU pair beat the stock scan. At 65,536 rows
the column allocated 512 KiB; the exact map allocated about 5 MiB.
The signature build amortized after roughly 9–19 measured probes
across these panels (map: about 32–136). These are generation-local
kernel prices, not production lock duration or PUT throughput.
[MA2849](../ma2849/PLAN.md) tests real native snapshot carry and
invalidation before selecting any change.
[Evidence](raw/summary.json).
