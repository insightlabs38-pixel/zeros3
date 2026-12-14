# MA3251: One-stamp maintenance portfolio for DF95/96

The [forward patch](sealed-df9596-multipart-maintenance.patch) applies
on DF95/96 close `e2a62797`, owner blob
`f116e8feb7e5f94ae39034b7d017d6f2b774aee7`. Exact result is
`48dce868f27ac2b8c743620b0fcb17fa591d4fea`; [inverse](reverse-df9596-multipart-maintenance.patch).
Use instead of stacking [MA3231](../ma3231/README.md) and
[MA3246](../ma3246/README.md) producer stamps. Separate from the
serving and Stats portfolios.

The combination changes only existing J2 grouped expiry and
no-observer multipart mark traversal. It leaves J1/small-burst
expiry serial, keeps the observed path, and introduces no new
format, liveness rule or retention setting.

Core focused checks include J1 and J2 acknowledgement cuts,
sealed prefix recovery, grouped eligibility, exact reachability
tables with and without an observer, shared loose and sealed data,
independent directory block census, missing-base refusal, unknown
J2 record refusal and producer identity. The cancellation-only
test lives in a separate file and has a [separate normal/race check](../ma3254/README.md);
it is not counted in the 12 core groups. No fresh latency claim.

All 12 core groups passed normally and under race. Physical test
measurements match between lanes, and both Linux amd64/arm64
builds passed. Reapplication and inverse are exact.
