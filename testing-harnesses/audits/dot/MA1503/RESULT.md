# MA1503: avoid launching a prefetch worker with no owned pages

When all pages are ready or already pending, prefetch owns none and the current worker has nothing to fetch. Refund the reservation inside the loop instead of creating a worker solely to refund it. Preserve the acquire operation, ready-page LRU promotions, pending waits, page counts and cold-fill path. Tests matched the ready data, exact LRU ordering, pending counters and zero final reservations in both variants.

The cached benchmark measures **enqueue plus drain**, not the stock API's prefetch-return time or any network requests. At one fully cached range it fell from 407→62 ns and 120→8 B (two→one allocation). At 32 disjoint ready ranges it fell from 13.8→1.9 µs with ~3,840→256 B (64→32 allocations). The eight-range incumbent had noisy outliers. Allocations tracked the number of ranges reliably; no service-level speed estimate.

This is deliberately smaller than [LR511](../LR511/RESULT.md)'s budget-policy arms. Preserve the current admission order and max budget. Next test lazy allocation of the prefetched page list, with separate true-cold and already-pending controls before qualification. Apply the test-only diff and fixture at DF71/72.
