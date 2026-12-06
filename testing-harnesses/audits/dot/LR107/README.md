# LR107: separate commit latency from queue-drain notification

**Finding: the wait after durability is material under shaped mixed
load.** Every waiter is released at the end of the drained queue,
not after its own durable-and-applied group. The instrumentation did
not change scheduling or release policy. Per-slice stamps are taken
after the mutator returns; the release stamp precedes channel closes.
Leaders run the dispatcher themselves; followers wait for their channel.

| Follower, 32 mixed writers | P2 p95 | P4 p95 | ≥1 ms P2/P4 |
|---|---:|---:|---:|
| Shaped existing, parts | 21.87 ms | 19.32 ms | 92%/91% |
| Shaped existing, roots | 19.76 ms | 19.88 ms | 89%/88% |
| Shaped MA169, parts | 14.91 ms | 15.88 ms | 90%/82% |
| Shaped MA169, roots | 16.01 ms | 17.76 ms | 85%/86% |
| Ambient MA169, parts | 0.39 ms | 0.59 ms | 1%/4% |
| Ambient MA169, roots | 0.51 ms | 0.36 ms | 1%/3% |

P95 is the median of five within-repetition p95s. Fractions pool the
five repeats. In shaped 75%-part mixes with MA169, follower p95 remained
9.32/13.95 ms for parts and 10.40/12.81 ms for roots. In shaped pure
parts, MA169 already collapsed the gap to 1.38/1.43 ms p95. For pure
roots the shaped follower p95 was at most 0.5 µs, and a single part
writer also had a negligible gap. This is not a universal sync result.

The native fence fixture paused a real serial abort before it wrote.
Both previous part rows were already visible and independently verified
as one authenticated group. The follower's completion channel was
still open. Release the fence and every part and the abort replay in
order. No early acknowledgment was implemented here.

Gap reduction is an upper bound, not a tail improvement prediction:
earlier returns change queue arrivals, and the submitting worker that
runs the dispatcher cannot return while it is still executing it.
MA170 will test only independent followers, keeping compound requests,
lead ownership, terminal operations and journal order intact.
