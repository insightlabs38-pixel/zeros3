# MA230: 7 KiB cuts save page blocks, but live migration duplicates roots

**PROMISING fresh; no live default or migration selected.** Actual
ZeroS3 Store publication, portable reconstruction, close/reopen,
snapshot deletion and page sweep reproduce the [LR149](../LR149/README.md)
physical win and its coexistence cost. Only the isolated builder
chooses a different minimum; no wire, reader or feature changes.

| Native catalog | All stock | All 7 KiB | Half old/new | Repage peak → after sweep |
|---|---:|---:|---:|---:|
| Three Git trees | 884,736 B | 667,648 B | 1,331,200 B | 1,503,232 → 667,648 B |
| Moving-width | 6,496,256 B | 5,373,952 B | 6,393,856 B | 10,661,888 → 5,373,952 B |
| Stable | 897,024 B | 667,648 B | 1,544,192 B | 1,544,192 → 667,648 B |

Git fresh is 24.5% smaller, but incremental conversion is 50.5%
larger until the old root expires. In the stable case, first and
second old-root expirations free **zero pages**; only the final old
root lifts the extra 876,544 B. Different seeded boundaries move
absolute numbers relative to LR149 but preserve the principal tradeoff.

Twelve stores and 60 publishes per native panel, plus replacement of
15 scratch descriptors. An independently built, unmodified MA229
reader accepted all 60 descriptors byte-for-byte in the focused race
repeat (61.46 s); the last surviving snapshots still matched after
each lifecycle. Allocation excludes inode/journal and peak excludes
other store data. No power-loss claim and no live migration command.

The [reproducible preview](REPRODUCE.md) is worth keeping for new
stores or an explicit, capacity-aware rollout. Next test packing
existing authenticated page bytes without switching cut policy.
