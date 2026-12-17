# DF91 state

- Owner token: df91f-da8a521b3024 (finishing owner; previous token df91r-e655a72cdd88, lease expired 2026-12-13T15:35:45Z unrenewed; remote research/df91 042247d3 unchanged at 22:02Z, taken over after >10 min grace). Earlier: df91-043c09000b61.
- Role: single owner (authority record storage and physical metadata frontier). Recovery resumes from committed scope, STATE, README, lab and raw evidence; original prompt not in the repository.
- Pin: research/next 690e79c4d9efcb166cc3f7a03fb5f9cc4a39c1bd (DF89_COMPLETE DF90_COMPLETE DF89_DF90_INTEGRATED; leases released; fast PASS and authority PASS on integrated tree f040c7f5).
- Lease: RELEASED at publication (was df91f-da8a521b3024, expiring 2026-12-14T03:00:00Z).
- Status: DF91_COMPLETE. Grouped authority records are the native default (ZEROS3_RECORD_GROUPS=0 keeps record files on a store without recgroup). Final frozen candidate 6d79c801: validate.sh authority PASS (retire-all 2191 pass/282 skip/0 fail, native 109 pass/11 skip/0 fail; raw/final-validate-authority.txt). validate.sh fast PASS on fd69d774 (raw/final-validate-fast.txt), which differs from the final tree only by the test-only DF23 fix. Earlier candidates: a76bc21b fast FAILED (maintDropBrokenRevived pubMu deadlock, repaired); fd69d774 authority FAILED (TestDF23DiskCacheRestart, pre-existing speculative readahead, test fixed; raw/df23-readahead.txt).
- Remaining: none. Published by fast-forwarding research/next from 690e79c4 to this commit.
