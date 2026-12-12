# MA1985 — backup inventory line parsing

Six rotated pairs across three valid inventories, 4,096 entries
each. The stock and alternative parsers return identical complete
callbacks, raw inventory SHA-256 and exact byte count. The test
charges real SHA-256 and fs reads, not tree capture or verification.

| Lane | Median cumulative allocation | Median process CPU |
| --- | ---: | ---: |
| Simple | 474,792 → 393,880 B | 1.73 → 1.64 ms |
| Nested synthetic names | 1,730,648 → 1,292,424 B | 3.45 → 3.50 ms |
| Near-cap single components | 16,983,464 → 17,105,560 B | 28.36 → 25.20 ms |

The combined prototype parses line fields as bytes, owns the path,
and iterates components without building a slice. The near-cap
case allocates slightly more; nested CPU is unchanged. No combined
parser patch chosen on this evidence; isolate component iteration.
