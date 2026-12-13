# MA2503: clean snapshot portable digest qualification

Take only MA2500's hash-only route on pinned DF84/85. Snapshot scanning can verify the exact legacy identity without asking for a second framed copy; callers that need that framed copy still use the original path. Check concrete SHA equality with empty/Unicode rows, portable compatibility, actual page sweeping and fail-closed handling, ordinary snapshot restore and targeted races. No descriptor-retention policy, format, physical deletion scope, or upstream branch change.
