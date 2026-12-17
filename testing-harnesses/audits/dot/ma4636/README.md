# MA4636: one marshal for typed registry sealing

A fixed digest slot allows the sealer to hash exactly the canonical
empty-digest byte stream and then fill the resulting SHA in place.
The generic writer remains the fallback when the exact suffix is
unrecognized. In ordinary and race, all tested final bytes and
receiver digests matched stock, including escaped content and old
reader re-encoding. Invalid registry validation outcomes were exact.

| Live / released rows | Ordinary stock / trial allocation | Race stock / trial allocation |
|---|---:|---:|
| 0 / 0 | 768 / 624 B | 1,096 / 952 B |
| 128 / 8 | 112.0 / 62.7 KB | 244.3 / 89.2 KB |
| 4,096 / 1,024 | 4.85 / 2.64 MB | 5.68 / 4.30 MB |
| 32,768 / 4,096 | 24.84 / 14.17 MB | 57.58 / 30.54 MB |

The largest fixture's 10.67 MB wire and all SHA bytes are unchanged.
These are four interleaved repeats per arm, not a transaction timing
or changed-capacity claim. [MA4666](../ma4666/PLAN.md) stages exact
standalone wire qualification separately.
