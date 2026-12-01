# Native identity inventory

| Native panel | Physical records | Record headers B | Pack index B | Pack payload B | Complete B | Existing locator generation allocated B |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| MDN ordinary CDC | 225 | 9,900 | 11,700 | 2,443,817 | 2,490,368 | 16,384 |
| MDN fine-small | 39,045 | 1,717,980 | 2,030,340 | 13,927,652 | 19,419,136 | 2,535,424 |
| Lua native archive | 137 | 6,028 | 7,124 | 445,834 | 495,616 | 12,288 |
| Edit/move native concat | 167 | 7,348 | 8,684 | 561,824 | 610,304 | 12,288 |

The audit inventories actual files, embedded authority roots, manifest
chunk references and traversed representation recipes. The native MDN CDC snapshot added one 4 KiB
block. The persistent similarity stage added another 16 KiB in that
fixture. Per-class logical bytes, allocated bytes, resident locator
arrays and construction counters are in the raw receipts.

FB06's native tag profile already reduces resident exact locator cost
to roughly 9 B per entry at scale. Its persisted rows still contain
the full digest and location, plus row CRC, alongside 64-bit tags.
The pack index also contains the same exact digest and location.
A locator can delegate exact membership to that immutable index and
preserve the verifier by binding every referenced row to the generation.
A smaller sorted exact dictionary and a one-copy pack index remain
separate controls. The namespace, journal and authority are unaffected.
[FB06](../../foundational/FB-06/README.md) · [Inventory](raw/audit.log.gz)

The fine MDN case is a useful upper bound. Removing the entire
3,748,320 B direct pack metadata would still leave 15,670,816 B of
complete allocation if every other byte cost stayed fixed. Payload
alone is 13,927,652 B, far beyond the native CDC store. Compact
metadata addresses a measurable cause of fragmentation, with
cross-record compression left to later batches.
