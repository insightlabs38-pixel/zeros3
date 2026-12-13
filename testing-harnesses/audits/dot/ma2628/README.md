# MA2628: does best-effort alias staging retain disjoint overlap?

Use MA2620's same delayed-first-descriptor and slow independent
signed closure. In the MA2621 engine, toggle only its bounded
alias-hint lookup, leaving both duplicate controls otherwise
identical. Record whether the later export starts before the
first descriptor settles, total wall time and exact results.
This complements actual alias traffic measurements; on a miss,
the hint must not create a new wait.
