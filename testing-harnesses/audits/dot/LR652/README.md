# LR652: bounded range planning model on LR649 extents
Models the actual LR649 member intervals using a fair shared link,
fixed per-GET delay, and four 1–4 MiB or two 8 MiB windows to cap
scratch at 16 MiB. No fsync, verification, disk staging, HTTP stack
or request-cost price model. Network-only timings are not comparable
to full restore elapsed. Model GETs/bytes reproduce the observed
stock and current 4 MiB / 4 KiB coalesced plans on these extents.
No model outcome justifies widening the default. Small tie differences
in model time are not meaningful; prefer fewer GETs at equal time.

The [WaRP preprint](https://arxiv.org/html/2610.29689v1) motivates
separating aggregate cost and largest work at finite concurrency.
This replay tests thresholded coalescing plus a finite-slot simulation,
not WaRP's optimal planner. Network share controls are in self-test.

`python3 replay.py --self-test`; then `python3 replay.py ../LR649/native.log`.
