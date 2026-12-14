# MA2920 · Does the small-reclaim floor keep its payoff under heavier changes?

MA2910 confirmed a 32 KiB record-only floor on a 120-updates/epoch
native fixture, but that workload can leave almost no dead bytes
within each group. LR821's bounded deadline is a way to avoid
postponing modest stale regions forever. Compare qualified
spotless-only, static 32 KiB and a two-call expiry under two
distinct update rates and spread/stable/rotating access, with one
real mid-trace reopen that invalidates volatile age tracking.

No group/tomb/lock semantics change outside the test selection.
Charge actual ext4 blocks, active/idle/copy bytes, retained tombs,
expiry-triggered selections, exact authority outcomes after
reopen and exact signed object responses. Higher-churn physical
holdouts matter more than any modeled win. New policy is still
experimental. Existing MA2908 is selected independently.
