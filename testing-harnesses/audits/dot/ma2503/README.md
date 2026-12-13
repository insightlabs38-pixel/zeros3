# MA2503: clean snapshot portable digest qualification

Take only MA2500's hash-only route on pinned DF84/85. Snapshot scanning can verify the exact legacy identity without asking for a second framed copy; callers that need that framed copy still use the original path. Check concrete SHA equality with empty/Unicode rows, portable compatibility, actual page sweeping and fail-closed handling, ordinary snapshot restore and targeted races. No descriptor-retention policy, format, physical deletion scope, or upstream branch change.

## Result
Exact engine 78352eb9767998abef90c6affe408e3bb3faca11 reapplied without fuzz. All five focused tests and two races passed, including portable snapshot compatibility, randomized page sweep, fail-closed validation and restoration. Portable readers still receive the original frame. MA2500 records the allocation effect; this clean validation adds no timing or format claim.
