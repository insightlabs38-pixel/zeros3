# MA3776: qualified in-place root FIFO alternative

This exact DF106/107 patch preserves admission identity, keeps
bounded quiet tickets and reuses the existing slice when filtering.
Visible backing size can trigger contraction independently of
stale count. Old slots are cleared. It is an alternative to the
copied MA3752 artifact, not an additional producer stamp.

Six ordinary and five race groups passed; both Linux builds and
exact reapply/inverse passed. Each native lane proved 24 signed
durable replacements, actual concurrent incarnation checks and a
wide visible array contraction. It does not claim to detach every
hidden prefix; MA3768 measures that separately, and the new-owner
MA3788 candidate preserves separate evidence for both.
