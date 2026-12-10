# MA1141: ordinary-open compaction avoids separate verification

**Preferred serving-only audit artifact: MA1140**, not MA1138. Compared three modes within one instrumented binary. Both normal and race completed 3,240 exact signed packed reads in the timed cohorts (warm, engine-cache purged, admission refused); zero fallbacks and deep Verify passed.

| Regime, per 60 requests | Stock: extra / swaps | MA1138 preprobe | MA1140 promote |
|---|---:|---:|---:|
| Both metadata caches warm | 0 / 0 | 0 / 0 | 0 / 0 |
| Root/wrapper cache purged per request | 0 / 0 | 40 / 0 | 0 / 40 |
| Root cap refuses all admissions | 0 / 0 | 40 / 0 | 0 / 0 |

Ordinary path ran 60 times in every cohort. It may reuse a parsed wrapper. Admitted wide roots retain 160 B of sample offsets instead of 5,128 B in both sparse arms. With no admission no dense map is cloned. For identical rounds, MA1140 instrumented packed-source bytes equal stock in both builds; MA1138 requests 0.2–0.3% more in the purged/refused lanes. This is the internal count of verified packed record bytes, not all syscalls or device traffic. Warm backing files in every regime.

On ordinary builds median paired allocation ratios to stock for MA1140 were 1.000, 1.008 and 1.007 respectively; per-round ratios ranged 0.967–1.036. CPU controls were noisy (purged MA1140 ratio 0.769–1.126 in the ordinary build; a race outlier about 10x). Do not claim stable CPU/p95 improvement, disk savings, or integration/default. The demonstrated difference is fewer open/verify operations without changing producer keys or requiring new format.
