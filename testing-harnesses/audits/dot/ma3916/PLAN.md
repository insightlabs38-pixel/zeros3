# MA3916: signed public whole CAR holdout for physical prefetch order
MA3904 reduces read calls in generated dense CAR, with identical
record bytes. Re-test exact actual public CARv1, wrapped CARv2 and
indexless CARv2 under the existing signed range/whole route,
packing the verified bodies into normal native packs first.
Compare physical calls, source bytes, request allocations and local
elapsed over reordered pairs; small signed clip is a negative control.
Keep no widening, no planner or format changes. No remote GET or
speed claim from local counters alone.
