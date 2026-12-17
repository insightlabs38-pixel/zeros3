# MA4764 complete: focused DF123/124 owner baseline

Unchanged pinned DF123/124 engine
`9ad1f5781e42094dc7573beacee8df0a469fac7a` from closure
`f6020da0439d4ae0cfb017bd66b943afba88cefd`. All 395 root inputs
were verified before capture. Fifteen groups passed normally and
under race: DF123 XML/query and page descriptor behavior, DF124
replay/fault and no-resend outcomes, and stock pack FD tests.
All three selected retire-all groups passed. Ordinary/race binaries
were hashed, and fixture storage is ext4.

This is independent focused intake, not a full authority gate.
Upstream reported a DF80 authority failure under load and a
passing strict rerun for that test. No cadence or coverage changed.
Next: recompute the idle-cap finding under DF123's atomic descriptor
marker, and test the duplicate locator traversal and replay payload
digest independently on this owner.
