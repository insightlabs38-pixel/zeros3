# MA1610: bounded dense prefix probe with exact fallback

Repeat MA1608 with a bounded consecutive-number probe. It returns
a fast page only when an extra live in-domain entry proves
truncation. Anything else falls back to the exact bitmap/sort
path. No persistent index and no changed marker rules. 126 exact
signed XML pages, all pointer order and marker controls exact.

| Scenario | Bitmap CPU / incumbent sort | Bounded probe + fallback CPU / sort |
|---|---:|---:|
| 10k dense, first 1,000 | .125 | .022 |
| 10k dense, late 250 | .295 | .018 |
| 10k dense, first 16 | .112 | .001 |
| Sparse first page | .192 | .247 |
| Sparse late page | .746 | .887 |
| End marker | .350 | .367 |

Median paired CPU ratios, synthetic map workload. The
probe hit all dense pairs and no sparse/end pairs. Keep it
gated to large uploads, since unsuccessful probes add work.
The bitset takes heavier sparse pages, and small requests keep
the incumbent sort. Qualify on real durable uploads and restart.
