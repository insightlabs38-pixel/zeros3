# MA3414: offered-load holdout for follower notification

The synchronized burst in MA3410 improved the median with an
injected slow barrier but had no clear p95 win, and batch end
did not get faster. Test fixed arrival times instead at 250,
700 and 1400 requests/s with the same 2 ms injected flush delay,
plus a native 1400/s control. Charge host scheduling lateness
in each request's measured elapsed time and report dispatch
p95 separately. Same valid bodies, GET/unchanged-version
controls and queue order. Do not advance on a median win alone.

## Result
Actual signed loopback, three ordinary pairs plus exact race
control. With the same added 2 ms per flush, at offered 700/s
GET-verified PUT p95 went from 488 to 269 ms and idempotent
sync from 488 to 269 ms; at 1,400/s medians were approximately
580 to 402/404 ms for the two lanes. Each of the three paced
pairs favored the candidate at those offered rates. At 250/s
and at 1,400/s with no delay, differences were small relative
to launch jitter. One high-rate stock replicate had elevated
dispatch p95 (25.5 ms); the other pairs still improved.

Durable unit counts varied with grouping; this is not an
always-faster storage-device or network claim. Exact signed
bytes and unchanged version responses were preserved in both
modes. MA3419 qualifies an optional patch, not a default.
