# MA4750 complete: release idle descriptors after pack-cache overcommit

Clean one-stamp patch on DF121/122
`fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94`. Release an entry when its
last reference goes away and transient overcommit still exceeds the
configured cache maximum. Active readers continue to hold their
descriptors: the patch closes beyond-limit, now-idle descriptors
outside the lock, and does not force a hard cap on active process FDs.

Ten groups passed each normal and race: exact signed fork and lost
reply behavior, concurrent writers, pack FD retirement/seal/move,
remote offload/reopen, and separate release matrix/refcounts. Two
retire-all cases, both Linux architectures, one producer stamp and
exact forward/inverse verification passed. In the 80-borrower burst
with a limit of four, the patch leaves four idle rather than 80.

[MA4744](../ma4744/README.md) isolates the cost: the forward-order
control reopens all four next-hot files, while reverse order did not
reopen them. This is a bounded-idle fix, not unconditional speed.
Do not stack producer stamps with the namespace scratch candidate.
