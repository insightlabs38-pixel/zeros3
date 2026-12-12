# MA2130: separate grouped-frame scratch from decoded-record sizing

Native grouped authority loads over three verified nginx-derived
records: one pin and valid two-/32-piece delta envelopes. Compare
caller-scoped scratch for frames up to 1 KiB, sizing verified sketch
and base arrays, and both. There is no cache or change to validation.
Each retained record still marshals exactly after other records load.

| Native frame | Stock / load | Scratch | Arrays | Both |
|---:|---:|---:|---:|---:|
| 96 B, pin | 1,552 B | 1,456 B | 1,552 B | 1,456 B |
| 293 B, delta | 2,152 B | 1,832 B | 2,032 B | 1,712 B |
| 1,313 B, delta | 5,640 B | 5,640 B | 5,520 B | 5,520 B |

Seven rotated trials of 1,024 native loads per mode. Allocation
savings are deterministic here, but timing is mixed. MA2133 adds
actual signed range controls and verifies a small rep-form record
before deciding whether a clean request-path change is worthwhile.
