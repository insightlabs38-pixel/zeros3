# MA1205: completion benefit depends on origin concurrency

576 exact signed loopback replies, eight alternating pairs, 8 ms
fixed artificial GET setup, width 2 or 8, three archives with bundled
and unbundled controls. Aligned joining kept identical wire bytes
in every paired scope. These are not production WAN measurements.

| Bundled whole | Paired median completion ratio, width 2 | Width 8 |
|---|---:|---:|
| curl | 0.543× | 0.844× |
| Pingora | 0.381× | 0.988× |
| SQLite | 0.363× | 0.992× |

Every width-2 whole pair improved, and width-8 timing ranges crossed
parity. First-body-byte measurements were noisy, and SQLite interior
had a 1.355× paired median first-byte ratio at width 2 without saving
a request. Pingora interior and SQLite interior completion stayed
roughly at parity. Curl interior improved at width 2 but not reliably
at width 8. Do not expand to partial ranges on this result.

Advance a whole-object-only variant with a budget guard. At low
prefetch capacity, joining a large window must not discard independently
admissible pack windows; preserve the original path as fallback.
