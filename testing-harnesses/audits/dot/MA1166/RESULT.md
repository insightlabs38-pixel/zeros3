# MA1166: live-cache prefetch accounting, three-way test

**Decision: no CPU claim; prefer the no-reprobe implementation only as an
accounting candidate.** MA1165 tests exactness separately. This replay uses
DF69/70, the LR435 scan/reuse schedule, two cache sizes, six counterbalanced
rounds, and three arms: original, owner-only with a re-probe (MA1161), and
owner-only without it (MA1165). All 27,648 timed signed responses were exact;
each arm passed deep verification and did not fall back.

| Cache | Re-probe CPU, paired min/median/max | No re-probe CPU, paired min/median/max | Final counted misses, median original/re-probe/no re-probe |
|---|---|---|---|
| 2 MiB | 0.812/1.605/2.684× | 0.861/0.985/1.128× | 940.5 / 613.5 / 613.5 |
| 4 MiB | 0.433/0.897/1.087× | 0.430/0.887/1.385× | 339 / 232.5 / 228.5 |

CPU is process user+system time; large outliers appear in several arms,
and allocations were within 0.2% of the original. At 4 MiB, the range crosses
parity in each correction and LR435's all-four slower re-probe pattern did
not repeat. At 2 MiB, the re-probe median was dominated by three spikes and
cannot attribute their cause; the no-reprobe median was near parity. Hits
and admissions had overlapping distributions; final throttles had the
same observed patterns at 4 MiB, and the no-reprobe arm added one observed
pattern at 2 MiB. Fewer reported misses are not evidence of fewer disk reads.
No recommendation on latency, policy defaults, or deployment from this test.
