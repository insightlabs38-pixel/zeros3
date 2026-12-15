# MA3860: demand can queue behind a wrong tail prediction

84 ordinary and 24 race loopback runs check exact demanded bytes,
expected drained GET/byte accounting and zero outstanding slots.
The timing starts after a 2 ms speculative lead and ends at demand
completion, before waiting for the full speculative drain. Origin
setup is held at 10 ms per admitted request. Medians from 7 ordinary
reordered rounds per cell, ms:

| Slots / prediction | Stock | Unbounded tail | Bounded tail | Drained KiB stock/unbounded/bounded |
|---|---:|---:|---:|---:|
| 1 / wrong | 10.80 | 29.40 | 19.11 | 16 / 64 / 32 |
| 1 / right | 21.54 | 19.36 | 19.17 | 48 / 48 / 48 |
| 4 / wrong | 10.76 | 10.99 | 10.97 | 16 / 64 / 32 |
| 4 / right | 21.28 | 8.66 | 10.96 | 48 / 48 / 48 |

Both tails helped in all 7 correct rounds per slot setting. They
lost all 7 wrong rounds at one slot; neither won most wrong
rounds at four slots. Wrong bounded pays an extra GET and doubles
wire even when queue timing hides the penalty. Independent-slotted
origin latency is synthetic and doesn't price a real shared pipe
or the frequency of wrong predictions. No default. MA3884 stages
native shared paced egress; LR944/LR945 provide separate models.
