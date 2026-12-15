# MA3608: actual signed foreground with validation pressure
Single background worker repeatedly validates a synthetic
but exact immutable part roster in a genuine store while
two clients issue 32 signed HEAD and 16 signed PUT calls.
All 48 requests start during the background loop in each
ordinary arm. HEAD headers and persisted PUT bytes exact
in ordinary and race. This is not a full 50 GiB completion
or an equal-total-work background timing experiment.

At 10k parts, five two-stock pairs: median HEAD p95
2.22/2.45 ms -> .91 ms with delayed allocation; PUT p95
8.77/8.48 -> 1.03 ms. Both beat both controls all five pairs.
Elapsed foreground 74–75 -> 7.8 ms. Fewer background calls
complete because the foreground ends sooner; measured
worker rate was ~2,180/s vs 1,765–1,820/s stock. The
preflight-only arm also improves wide p95 and is a little
faster on all-valid input. 511-row stock path is mixed.
Keep the early rejection allocation protection
and preserve the post-32 error caveat; no production p95 claim.
