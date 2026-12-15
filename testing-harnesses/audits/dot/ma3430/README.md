# MA3430: sealed first privately owned journal-unit roster
Standalone DF104/105 patch on `b82b981af56f90bbc8201e3eb055948b738b2ffa`.
The first nonempty private segment roster is adopted directly. Later
segments still append, and original sorting, duplicate verification,
full payload/record checks, frame errors and recovery behavior remain.

The independent native fixture matched 512 complete units after
splitting real records into two nonempty segments plus an empty
segment and a separate duplicate unit. All 32 sampled signed bodies
per lane were byte-exact. Seven ordinary/six runtime race groups,
real lost-journal recovery, both Linux builds and exact reapplication
passed. [MA3423](../ma3423/README.md) priced its small whole-open
allocation benefit separately; no latency claim.
