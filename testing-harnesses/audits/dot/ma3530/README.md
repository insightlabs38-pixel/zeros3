# MA3530: expiry batching and signed foreground coexistence
Real signed equal-count cohorts with 16 HEAD and 16 durable PUTs
during up to 128 automatic expiries; separate v1/J2 with either
direct sync or a deliberately delayed sync hook. Normal and race
retained every foreground write and exactly the intended upload
scope after reopen. Canceling in the first width-16 sync left
that group committed, returned cancellation before the next group,
and retried to convergence in both formats.

At injected 200 us per sync, width 16 expired the batch in
median 6.54/7.32 ms (v1/J2) vs 138.18/138.66 ms for stock,
lower 4/4 each. All 32 signed requests overlapped at this width.
PUT p95: 4.72 -> 4.35 ms (3/4 favorable) in v1 and 4.69 -> 4.80
ms (2/4) in J2. Read tails are workload-specific. Without delay
only about one or two requests overlapped the fast expiry; the
ordinary p95 there is not a broad interference result.

Advance bounded 16 as a clean alternative after actual process
cuts. Do not assert an across-format foreground speedup or hide
the explicit cancellation granularity.
