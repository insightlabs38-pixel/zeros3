# MA243 complete: soft birth boundaries reproduce on physical ext4

**Selected for packed experimental follow-up, not the normal engine.** The new LR154 holdouts contain real verified metadata pages, but their object histories are generated. Seal the five test plans, verify exact native rows under every prefix expiration, punch only confirmed aligned dead ranges, and return to zero allocated bytes at full expiry. Per normal/race run: 165 filesystem states and 270 root-sequence reads. All model file counts, mapped regions, opens and bytes agree.

| Final retained bytes on ext4 | Global digest | Soft birth | Fit guard |
|---|---:|---:|---:|
| Sliding prefix | 2,310,144 | 1,552,384 | 1,544,192 |
| Alternating families | 2,297,856 | 1,503,232 | 1,482,752 |
| Narrow tail | 196,608 | 167,936 | 167,936 |

Soft birth keeps narrow tail at one file instead of the twelve hard birth files at the start. It cuts allocation after expiry by 14.6–34.6%, versus a possible growth of 0.13% at first publish. The sparse baseline spends additional st_blocks beyond SEEK_DATA-mapped ranges; mapped space follows the physical model. Measured initial descriptor opens 1,124→36 and 1,316→66 on the larger histories, one→one on the small history; these aren't proportional latency wins. Timing evidence is recorded against duplicate digest A/A without claiming hardware-cold performance.

Fit guard saved 8–20 KiB more on the two larger trials at the expense of four more files at first publish each. The simpler soft planner is the better next preview. Still missing: a broader production retention distribution and transactional native migration using real current roots, reusing the existing exclusive leases before considering any default.
