# MA3866: collect real verified physical atoms before pricing coalescing
LR945 used synthetic plans. Capture the real per-call resolved pack
intervals for v1/v2 CAR and flat TAR under the existing guarded control.
Pack within the fixture using normal reachability/compaction, without
editing production hooks or repo formats. Use existing verified-fetch
and source-close observers, requiring observed bytes to reconcile with
native source stats and snapshot locators. Run cold and materialized
warm cases, exact sparse, clustered, and dense output. Never assume
records from separate serial calls can be issued together or that
every actual fetch is a known dependency before earlier decode.
