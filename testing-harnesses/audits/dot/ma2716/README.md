# MA2716: Split reader-queue wakeups, do not adopt

Replace reader/dispatcher broadcasts with distinct condition variables:
one slot wakes one claimant; one arrived result wakes the sole dispatcher.
Only shutdown broadcasts to all waiting claimants. Keep read order and
cache/reuse admission unchanged.

The small abstract model enumerates 45,734 reachable states for 256
read-count/worker/window combinations and finds no split-wake deadlock.
Replacing broadcasts with a single signal on one shared condition is
not equivalent: five reads, two workers, four claim slots can deadlock.
This abstraction omits runtime scheduling cost and actual I/O.

Five paired runs for each row, through the real verifier on one warm pack,
with and without shared reads. Ratios are paired medians; values below
1 favor split wakeups. Go ran with two processors, the worker parameter
is the test's verification fan-out.

| Shared reads | Workers | Elapsed | Process CPU | Faster elapsed pairs |
|---|---:|---:|---:|---:|
| No | 2 | 0.978 | 1.005 | 3/5 |
| No | 4 | 0.968 | 0.959 | 3/5 |
| No | 8 | 1.202 | 1.160 | 0/5 |
| No | 16 | 1.072 | 1.016 | 2/5 |
| Yes | 2 | 1.005 | 0.981 | 2/5 |
| Yes | 4 | 1.142 | 1.030 | 0/5 |
| Yes | 8 | 1.081 | 0.923 | 2/5 |
| Yes | 16 | 1.521 | 1.318 | 2/5 |

Allocations were essentially unchanged. Correct routing is not enough
to improve this implementation: high-worker unique and several shared
controls lost. Keep the original broadcast strategy and leave this
experiment out of the verification bundle.

Code-only against MA2709 `181564091a87c519b101d643ddbbba4376b92c61`;
experiment blob `c9d8c90ba4696cb11c0f10d2edea9900703836ec`.

Six focused and six race groups passed, including physical damage and
the window report equivalence tests. This is a reproducible negative
performance result, not a recommendation to change either condition.
