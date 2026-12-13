# DF91 state

- Owner token: df91r-e655a72cdd88 (recovery by the DF92 designated integrator; previous token df91-043c09000b61, lease expired 2026-12-13T11:07:55Z unrenewed, taken over after >10 min).
- Role: single owner (authority record storage and physical metadata frontier). Recovery resumes from committed scope, STATE, README, lab and raw evidence; original prompt not in the repository.
- Pin: research/next 690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd (DF89_COMPLETE DF90_COMPLETE DF89_DF90_INTEGRATED; leases released; fast PASS and authority PASS on integrated tree f040c7f5).
- Lease: expires 2026-12-13T15:35:45Z at the latest; active until its recorded expiry, then lapses (not renewed while blocked); next owner may resume per the lease rule.
- Status: INCOMPLETE, blocked pending owner authorization. Frozen tree 05ccbddec: focused native+retire PASS; validate.sh authority PASS (retire 2190 pass/0 fail, native 109 pass/0 fail); validate.sh fast FAIL on one pre-existing scheduling-dependent test, TestDF88BodyProofsWithinBudget/base-chunk (fails identically on the pin under GOMAXPROCS=1; raw/df88-budget-gomaxprocs1.txt). Later commits are docs/STATE only.
- Remaining: owner authorization for ONE of: (a) a single validate.sh fast rerun on 05ccbddec, or (b) a test change making the DF88 overlap assertion deterministic (then fast rerun). Then DF91_COMPLETE and fast-forward publication to research/next; DF92/DF93 wait on it. Grouped-record native default remains a separate owner decision (not required for closure).
