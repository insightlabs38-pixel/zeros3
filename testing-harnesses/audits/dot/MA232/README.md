# MA232: Append committed locator deltas instead of rewriting the map

**PROMISING above the sync-dominated range; preview only.**
An existing MA231 slab migration rewrites a growing registry after
each batch. Append a length-, checksum- and chain-checked delta;
sync it, then atomically replace and sync the commit cursor. Reopen
by validating exactly the cursor-authorized prefix. Ignore provisional
tail bytes, but reject committed truncation or invalid chain data.

36 synced batch chains and 54 post-open timing cells, including
duplicate stock. Full and delta locators map every exact digest to
the same segment/offset/length. Lifetime source write bytes include
registry body or delta plus cursor, not SSD or journal traffic.

| Locators | Full registry write | Delta + cursor write | Paired sync time | Stock A/A |
|---:|---:|---:|---:|---:|
| 109 | 10,676 B | 5,241 B | 1.585× | 1.048× |
| 718 | 295,296 B | 34,214 B | 1.421× | 1.009× |
| 8,192 | 34,033,912 B | 389,584 B | .804× | 1.083× |

The 8,192 case reopens 1.223× stock (A/A .866×). Its final physical
locator files are 389,120 B vs 364,544 B stock. Small sync regressions
show why fewer written bytes do not imply lower latency. Both writers
here reopen before every batch, rather than using a warm writer map.

Exact lifecycle confirms unpublished partial tail does not advance
view, retired keys can reappear at a new location, duplicate live
add is rejected, and a committed truncated tail fails. Focused
race passed. Locator-only fixtures, not actual packed-data resurrection
or a new engine format. Next: independently verified checkpoint plus
bounded replay, without introducing new retirement authority.
