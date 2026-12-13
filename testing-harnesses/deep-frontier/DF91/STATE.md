# DF91 state

- Owner token: df91f-da8a521b3024 (finishing owner; previous token df91r-e655a72cdd88, lease expired 2026-12-13T15:35:45Z unrenewed; remote research/df91 042247d3 unchanged at 22:02Z, taken over after >10 min grace). Earlier: df91-043c09000b61.
- Role: single owner (authority record storage and physical metadata frontier). Recovery resumes from committed scope, STATE, README, lab and raw evidence; original prompt not in the repository.
- Pin: research/next 690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd (DF89_COMPLETE DF90_COMPLETE DF89_DF90_INTEGRATED; leases released; fast PASS and authority PASS on integrated tree f040c7f5).
- Lease: df91f-da8a521b3024, expires 2026-12-14T01:30:00Z (renewed before expiry while active; released at publication).
- Status: ACTIVE, FROZEN for final qualification (frozen commit: the "frozen" commit after 7157f3cd). Discovery on the working tree before freezing: normal-mode candidate set (414 tests touching record paths, bodies/ or features) 308 pass / 106 skip / 0 fail; authority-mode (retire-all) candidate set (405) 1 fail, TestDF40Compat, fixed. Earlier evidence on 05ccbddec kept in raw/validate-*.txt.
- Remaining: final focused + DF88 (GOMAXPROCS=1 and default) + targeted race + validate.sh fast + validate.sh authority once on the frozen tree; receipts; DF91_COMPLETE; fast-forward research/next; release lease.
