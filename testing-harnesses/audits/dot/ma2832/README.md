# MA2832: reload-side retirement filtering when there is nothing to hide

The one-site empty-map check skipped all table visits and preserved the
existing snapshot. In the 65,536-descriptor empty lane, stock filtering
cost about 490 µs per call; the guard was near timer resolution. In the
128-descriptor allocated-empty control, it removed roughly 1.1 µs per call.
Neither arm allocated in these cases. Do not treat the near-resolution
CPU ratio as a reload speedup.

A second guarded arm also skipped a map containing only unswapped
entries (about 1.35 ms per large stock call). With six genuinely swapped
entries, all three arms marked the same ordinals, preserved the old
snapshot, and allocated the same amount. Retain the pending-only
extension as a diagnostic until that case is measured on a real reload
lifecycle. The simple empty guard is being priced in complete native
reload in [MA2833](../ma2833/PLAN.md).
[Summary](raw/summary.json).
