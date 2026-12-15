# MA3347: price a direct ordered history planner

The bounded prototype no longer keeps a snapshot map or
sorts copied keys: the captured namespace view emits keys in
byte order. Selected groups alone are retained for one exact
result reservation. Ordinary and race matched archived rows,
key ordinals, validation errors and empty cases before/after
reopen. No engine change is selected yet.

The native 1,024-key overlay fixture had five historical rows
per key. Four matched rounds:

| Selection | Stock allocated | Ordered allocated | Stock median time (first / last) | Ordered (first / second) |
|---|---:|---:|---:|---:|
| None | 360,376 B | 392 B | 389 / 427 µs | 63 / 60 µs |
| Two per key | 638,904 B | 450,600 B | 492 / 541 µs | 316 / 399 µs |
| All 5,120 | 1,056,696 B | 868,392 B | 589 / 696 µs | 641 / 471 µs |

Dense time varied. The no-selection comparison also captures
MA3345's simple shortcut: do not attribute the entire gain to
the ordered walk. [MA3354](../ma3354/PLAN.md) isolates both
against a genuine published table, checks a concurrent
generation swap, and preserves the no-partial-result contract.
