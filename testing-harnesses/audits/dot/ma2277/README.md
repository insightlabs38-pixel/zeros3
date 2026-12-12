# MA2277: Lazy GC leaf paths on actual ext4 graph-backed trees
Repeat the 6,144-key MA2276 native graph-delta fixture on ext4 under a
43-byte root, with real versions and prune. The fixture is scratch-only,
not operating on the user's store. Orders, identities, counts, byte sizes
and the first 32 eligible entries agree in all 81 read-only inventories.
Both stock labels run the same original code.

| Native case | Candidate CPU vs stock A / B | Candidate allocated bytes vs A / B |
|--|--:|--:|
| Quiet | 0.843× / 0.880× | 0.753× / 0.754× |
| 1,024 expired candidates | 0.932× / 0.951× | 0.794× / 0.794× |
| Budget 32 | 0.965× / 1.000× | 0.975× / 0.975× |

Nine pairs per contrast. All nine quiet allocation measurements and
8/9 and 9/9 CPU pairs improved against the respective stock labels.
The bounded case has little work removable and no robust CPU advantage.
All results refer to ordered enumeration after an actual DF82 delta mark.
Neither the exact selection nor the destructive phase, storage footprint,
and amount reclaimed changed. The candidate warrants the narrow clean patch.
