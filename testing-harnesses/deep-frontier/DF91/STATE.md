# DF91 state

- Owner token: df91-043c09000b61
- Role: single owner (authority record storage and physical metadata frontier).
- Pin: research/next 690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd (DF89_COMPLETE DF90_COMPLETE DF89_DF90_INTEGRATED; leases released; fast PASS and authority PASS on integrated tree f040c7f5).
- Lease: active, expires 2026-12-13T11:07:55Z.
- Status: active, INCOMPLETE. Checkpoint: cost map (loose vs grouped at 2k/50k records), literature notes, packed resident index retained (focused native/grouped/race clean; source map and producer source regenerated). Decision needed from the owner: grouped records as native default requires pinning ~11 existing legacy-layout tests (B9) -- not done without approval.
- Remaining: grouped-default decision; negative-lookup path (legacy probe, double refresh) on the GET path; publication batching across optimizer applies; cost-benefit/age compaction (LFS) vs fixed 0.75 threshold with repeated-cycle measurements; optimizer roundMeta pricing of grouped records; realistic corpus (optimize/prune/GC cycles) and foreground GET/PUT p99 under churn; freeze; focused regression native+retire; validate.sh fast and authority; final README/IDEAS; DF91_COMPLETE.
