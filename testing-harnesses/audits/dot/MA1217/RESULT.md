# MA1217: exact raw record scratch avoids repeated growth

Raw read-index builds from real curl, Pingora and SQLite cold packs at
two alignments retained exactly the same emitted bytes, hashes, proofs
and signed ranges as stock. The three raw packs produced 336 index rows
per arm. DEFLATE/LZRC with cited dictionaries acted as independent
controls; 56 signed range replies after publication were exact.

| Raw arm | Median allocated bytes | Paired CPU median |
|---|---:|---:|
| Stock | 3.375 MB | 1.000× |
| Max eligible raw scratch only | 1.753 MB | 0.984× |
| Exact wire output layout only | 3.131 MB | 0.992× |
| Both | 1.509 MB | 0.971× |

**Advance max-only.** All six pairs saved 48.1% raw allocation; paired
CPU crossed parity. It didn't allocate scratch for pure compressed
controls. The output layout add-on buys less and its trial made the
DEFLATE control about 8.5% slower in all six CPU pairs. Keep it
experimental rather than introducing another output layout path.
