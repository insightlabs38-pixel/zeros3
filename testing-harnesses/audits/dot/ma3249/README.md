# MA3249: Dense first-page capture reserve, held on writer tails

Compare the existing bounded first-page partition in all arms.
The candidate reserves capture capacity only after 4,096 of the
first 5,120 examined uploads match, with a requested ceiling of
65,536 pointers. Small/late/grouped/prefix routes retain stock;
the global-size guard alone does not reserve a sparse page.
Candidates do not persist a roster or change the page format.

| Matches among 65,536 | A / B / A allocated bytes per call |
| --- | ---: |
| 512 | 9,840 / 9,784 / 9,840 |
| 4,096 | 155,248 / 155,192 / 155,248 |
| 32,768 | 1,302,128 / 1,302,072 / 1,302,128 |
| 57,344 | 2,170,480 / 679,480 / 2,170,480 |
| 65,536 | 2,776,688 / 679,480 / 2,776,688 |

Medians of three method repetitions; only the dense allocation
wins are robust enough here. The 4,096-match timing control was
slower than both baseline medians despite allocation parity.

On the real signed LIST plus unrelated signed Create/Abort workload,
client LIST p95 beat both matched stock-partition arms in eight of
16 traces. Writer results varied. At 15 ms/32 rows the median scheduled
writer p95 was **15.51 / 254.21 / 13.64 ms**; the candidate stalled
in two repetitions. A stock trace also stalled to ~703 ms. At
36 ms/1,000 rows writer client p95 improved in all four trace pairs
but does not waive the other cell. Do not make it default.

The runner matched 960 normal and 240 race LIST bodies, 2,160 signed
Create/Abort pairs, and 120 exact density/fallback pages per lane.
The 65k roster
is synthetic; HTTP calls and the writer journal operations are real.
[MA3253](../ma3253/PLAN.md) tests whether blocking profiles support a
lock-hold hypothesis; these tail results alone cannot attribute it.
