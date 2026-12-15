# MA3566: fixed-budget delimiter preaggregation
This current-owner alternative starts after the MA3558 capture
and uses the already-known zero-copy delimiter prefix in both
arms. Compare two stock arms to avoid mistaking drift for
selector speed. Guard at 2,048 candidate rows, 16 of 64
sample duplicates, 1,024 collected units hard ceiling.
No update-path index and no write-side behavior change.
MA2437/MA2439/MA2444 are the historical context.

Exact public signed output in 35 byte-matched page pairs
ordinary and race, including three-byte and four-byte Unicode,
multi-character delimiter and raw continuation markers.
Six direct method shapes pass the stock oracle. At 16,384
rows, four-group and late dense median costs fall from about
24/12 ms to 7/5 ms per five calls, no capture allocation gain.
With 128 groups elapsed is mixed/regressive and the
mostly-unique probe consumes ~0.54 MB extra per five calls;
flat and no-delimiter controls keep their allocation.
Keep experimental, do not promote the current guard.
