# MA3414: offered-load holdout for follower notification

The synchronized burst in MA3410 improved the median with an
injected slow barrier but had no clear p95 win, and batch end
did not get faster. Test fixed arrival times instead at 250,
700 and 1400 requests/s with the same 2 ms injected flush delay,
plus a native 1400/s control. Charge host scheduling lateness
in each request's measured elapsed time and report dispatch
p95 separately. Same valid bodies, GET/unchanged-version
controls and queue order. Do not advance on a median win alone.
