# MA3902: current remote knobs do not rescue a wrong guess
Shared-paced loopback tested explicit tail hints with three profiles:
knobs off, readahead only, and current readahead/hedge/adaptation
enabled. The fixture still holds cache size, origin slots (four)
and 10 ms setup fixed, so this is not deployed behavior. 180 ordinary
and 72 race subcases reproduced bytes and drained without leftover
queues. With current knobs enabled, bounded tail medians were:

| Pace | Correct no-tail→tail | Wrong no-tail→tail |
|---|---:|---:|
| 4 KiB/ms | 36.95→25.00 ms | 15.82→18.37 ms |
| 4 KiB/3 ms | 58.37→50.01 ms | 22.74→34.78 ms |

Bounded predicted tails won all five correct comparisons in both
current-knob cells and lost all five wrong comparisons. Correct tail
held 48 KiB, wrong doubled 16→32 KiB. The unbounded current-knob
case occasionally sent an additional request with the same completed
byte count, so don't conclude that request and body accounting
are identical when hedging is enabled. No default; the empirical
tradeoff persists under all three exercised profiles.
