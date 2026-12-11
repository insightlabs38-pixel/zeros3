# MA1619: small replay-only cache for repeated multipart rosters

All arms include the MA1618 page workspace. Existing replay
remembers the latest verified page root and size. Retain a
test-only two/four-entry cache of recent *validated* small
rosters as well. Keys include exact root and total size; no
unverified read is cached. Tested with 192 durable native
part records per history, 48 exact signed ListParts pages,
and all part numbers, ETags, sizes and chunk rosters verified.

| History | Page files read: one / +two / +four | Allocated B: one / +four |
|---|---|---:|
| Adjacent duplicates | 4 / 4 / 4 | 440,560 / 440,280 |
| Alternating two | 384 / 4 / 4 | 4,103,536 / 440,560 |
| Cycle of four | 384 / 384 / 8 | 4,106,824 / 482,456 |
| Unique | 384 / 384 / 384 | 4,122,312 / 4,134,620 |

Allocation medians over four interleaved reopen pairs. Warm
filesystem measurements and deliberately constructed publication
patterns, not traffic evidence. The extra state exists only
while replaying; adjacent duplicates already benefit. Confirm
with actual interleaved signed part uploads before selecting.
