# MA1531: real-store holdout for the offload grouping slab

Factored four native dry-run arms: stock, binary live-set only,
short-circuit sort plus one slab, and both. Real curl member files
plus original archive were the small control. Held-out store had 192
offloadable arrival packs, one protected metadata pack, several
retained versions per key, and selected 9 packs with 183 pending
under the bundle/cap arm. All 64 ordered plans, usage entries and
reports matched exactly.

| Holdout history lane | Stock | Binary only | Slab only | Both |
|---|---:|---:|---:|---:|
| Standalone allocated bytes | 2,819,472 | 2,056,856 | 2,821,712 | 2,058,772 |
| Capped bundle allocated bytes | 2,843,440 | 2,080,620 | 2,813,344 | 2,050,600 |

The slab's best whole-plan saving beyond binary is ~1.4%; standalone
allocation is slightly worse. Wall times varied, including worse
timing on some release arms. Keep the production grouping layout;
the larger synthetic MA1530 win is not a whole-plan win here.
