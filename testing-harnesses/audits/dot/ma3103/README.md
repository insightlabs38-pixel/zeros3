# MA3103 · Preserve the unbounded prefix before doing a bounded scan

Both alternatives matched 20,000 exact cut controls. The per-request
candidate ran in 0.28–0.61× the stock median on the four data-bearing
multi-submission lanes; unchanged-path medians ranged from 0.57× to
1.22× there. It also avoided MA3100's regressions for zero-data and
large single-submission controls. The one-record, one-request timing
was 5.0 vs 4.7 ns; the identical path was 5.2 ns.

Native kernel only. Advance the simpler per-request candidate and
an exact short-queue return for MA3107's full transaction check.
