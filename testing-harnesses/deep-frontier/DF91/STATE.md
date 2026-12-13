# DF91 state

- Owner token: df91f-da8a521b3024 (finishing owner; previous token df91r-e655a72cdd88, lease expired 2026-12-13T15:35:45Z unrenewed; remote research/df91 042247d3 unchanged at 22:02Z, taken over after >10 min grace). Earlier: df91-043c09000b61.
- Role: single owner (authority record storage and physical metadata frontier). Recovery resumes from committed scope, STATE, README, lab and raw evidence; original prompt not in the repository.
- Pin: research/next 690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd (DF89_COMPLETE DF90_COMPLETE DF89_DF90_INTEGRATED; leases released; fast PASS and authority PASS on integrated tree f040c7f5).
- Lease: df91f-da8a521b3024, expires 2026-12-14T03:00:00Z (renewed before expiry while active; released at publication).
- Status: ACTIVE, FROZEN (second candidate, the commit after a76bc21b). First candidate a76bc21b: focused 60 pass/4 skip, subtests 67 PASS, DF88 5/5 GOMAXPROCS=1 and 5/5 default, targeted race clean; validate.sh fast FAILED (1 timeout: TestDF39OrphanBodyReusedDuringPass/maint-swapped, a pubMu self-deadlock in maintDropBrokenRevived reachable only with grouped records). Repaired (authRetireManyLocked); DF39/B4/DF81/DF82/DF91 focused 0 failing, -race clean, retire-all clean. Authority lane not yet run on any final candidate.
- Remaining: validate.sh fast rerun and validate.sh authority on this frozen tree; receipts; DF91_COMPLETE; fast-forward research/next; release lease.
