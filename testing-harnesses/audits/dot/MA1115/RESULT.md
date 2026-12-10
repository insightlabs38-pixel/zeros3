# MA1115: direct 88-byte Parquet projection vs post-parse conversion

**Keep the memory experiment; do not select direct projection for rollout on the current timing evidence.** Both variants retain the same projected rows and satisfy identical cache geometry. The direct path decodes replay fields during validation rather than materializing the full rows first. Normal and race both verified the signed ranges, same charged residency at 2 MiB, cold input fixtures, and Verify bypass.

| Signed mix | Hits / 32, both paths | Direct / no memo CPU | Direct / indirect CPU | Direct / indirect alloc |
|---|---:|---:|---:|---:|
| One wide | 31 | 0.41× | 1.21× | 0.95× |
| Two wide | 30 | 0.62× | 1.33× | 0.96× |
| Four | 28 | 0.64× | 1.14× | 0.96× |

The direct path used less cold parse allocation than full rows (49% less on the wide pair, 30% less on real V2+Brotli). Relative to the indirect projection it removed ~3% of wide cold allocation and no material narrow cold allocation. Direct cold CPU matched or improved indirect medians, but the signed CPU result moved the other way. As the stored geometry and hot-hit implementation are the same, three noisy rounds do not isolate the cause; do not erase the observed regression or assert a sustained CPU improvement. Preserve the lower-budget experiment independently of the clean MA1106 recommendation. Full test sources and raw measurements are included.
