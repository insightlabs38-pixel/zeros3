# MA2221: Reuse positive locator results within one offload pass

Keep the same captured pack snapshot, exact full digest keys and most recent positive primary result only in a bounded pass-local table. Compare 0, 64 and 512 slots on 192 keys with three generations plus a middle snapshot, through resident and actual persisted locator lanes. All 42 dry reports, cohort hashes and ordered groups match stock.

| Locator fixture | 0 / 64 / 512 actual probes | 64 / 512 alloc ratios | 64 / 512 wall ratios |
|---|---:|---:|---:|
| Shared, resident | 3,464 / 2,711 / 1,548 | 1.002 / 1.013 | 0.999 / 0.855 |
| Fanout, seven persisted runs | 3,687 / 2,297 / 821 | 0.959 / 0.918 | 0.905 / 0.865 |

Persisted wall improved in 6/7 for both sizes and allocations in 7/7. Resident allocation rose by the bounded table itself and the 512-slot wall effect held only 4/7. This shows a promising persisted-locator lane, not a universal setting: location type and reuse distribution are deliberately treated as separate questions. Next run a cold unique-content control against persisted locators.
