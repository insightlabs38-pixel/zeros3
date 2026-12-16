# MA4324: emitting cursor bytes directly helps long, narrow pages

Four signed arms separate exact token-capacity reservation from
direct base64url append into the existing XML body. 8,196
standalone byte/width checks plus 96 ordinary and 16 signed race
cells. Original invalid-token and delimiter-continuation controls
pass; short/long token forms and full page bytes are unchanged.

Six interleaved rounds, 16 signed requests per arm:

| Shape | Stock alloc | Reserve alone | Direct alone | Both |
|---|---:|---:|---:|---:|
| One key, 42-byte token | 188.6 KB | 190.6 | 187.0 | 189.1 |
| One key, 1,118-byte token | 437.3 KB | 371.7 | 386.1 | 320.5 |
| 24 keys, 1,118-byte token | 2,528.6 KB | 2,593.8 | 2,477.1 | 2,542.6 |
| Untruncated, no token | 4,362.4 KB | 4,362.4 | 4,362.1 | 4,362.1 |

Combined long one-key case used 27% fewer allocated bytes and
0.372 → 0.288 ms median CPU, 6/6. Capacity changes crossed
allocation buckets unfavorably in two other shapes; the direct
factor is the more consistent allocation-only direction.
Nontruncated is a placebo. No wire or default change.
