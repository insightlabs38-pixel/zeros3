# MA4560: see whether a warm rejected prefetch range stalls cold work
An earlier run that cannot reserve the speculative budget makes prefetch
return before later disjoint runs. Distinguish genuinely missing work
(which preserves current priority) from an over-budget run that is already
resident. Use a real local signed ZeroS3 backend, warmed by demand, with
warm/one-hole/cold controls. Observe enqueue and physical GET ownership of
the second run and exact first/later bytes. No WAN timing claim.
