# MA3311: Compact recent authority ring, sealed on DF99/100

Pin DF99/100 engine `be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9`.
Stamped engine `1ff4ef1b4d9871b4cd58c03ee43353307b033ea7`.
Apply the [forward patch](sealed-df99100-compact-authority-recent.patch)
on that exact owner only; [inverse](reverse-df99100-compact-authority-recent.patch)
returns byte-identically. Do not stack another producer stamp.

Only the finished 32-step recent ring changes: retain the
terminal status and existing unique digest slice. Closing and
spilling of authority body data, signing, error order and all
live transport ownership are unchanged. [MA3308](../ma3308/README.md)
observed 231,435 B of already closed body capacity plus 220
descriptor rows and 102 missing-map entries no longer held,
while all 110 required digests stayed present. This is the
fixture's retained capacity, not an RSS or throughput claim.

Eight native groups passed ordinary/race: stale ring and wrap,
equivalence, partial failure, lost reply, lookahead, mixed and
conflict admissions, producer proof. Both Linux builds passed.
The inherited matrix logs use the MA3308 scenario label.
[Normal](raw/focus.log) · [Race](raw/race.log) · [Builds](raw/build-artifacts.txt)
