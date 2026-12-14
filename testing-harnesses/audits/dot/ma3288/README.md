# MA3288: Standalone verified-span cache admission

The [optional patch](sealed-df9798-deferred-span-door.patch)
and [exact inverse](reverse-df9798-deferred-span-door.patch)
apply to DF97/98 close `0fdbf475832f35958a30492e6ac991f73e5df0e1`
(engine `aa73397937384e88f2646b2417ef8ce3327ffb0d`).
This does not stack with other producer-stamped alternatives.

A first qualifying small read from a remote pack marks the chunk
for future whole-chunk admission only after its span verifies.
A warm cache hit, local read, ineligible span or existing repeat
still goes through its usual path. No new cache capacity, hedging,
timeout, retry, on-disk or wire format. This stamp does not need
the exact-span hedge sharing change.

All 14 named groups passed in ordinary and race lanes, including
producer identity and 144 exact signed ranges per lane (nine
cases), one with a bounded origin 503. Both Linux architectures
built, and the inverse restored exact owner bytes. The stamped
engine is `da6fa1bf6523fb520ea25e8e895a5aa8cf32fff7`.

At 8 ms injected origin delay, the patch's burst cases retrieved
16 KiB for a same-span cohort, 32 KiB for two spans and 128 KiB
for the spread case in both lanes. Serial stayed at 96 KiB.
[MA3286](../ma3286/README.md) is the separate A/B/A evidence;
this is a standalone qualification, not another timing comparison.
[LR899](../lr899/README.md) did not find short-gap exact repeats
among sampled small CDN-miss ranges, so keep deployment
expectations conditional on the actual access mix.
