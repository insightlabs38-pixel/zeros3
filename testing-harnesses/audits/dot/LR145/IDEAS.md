# LR145 next steps

**DOT-I-LR145-01, stable charge with canonical provenance only.**
A packed manifest's byte width cannot be recovered from decoded
time alone when an imported producer used a different accepted
formatting. Capture actual on-wire token width in normal manifest
validation (or use creation provenance), compute the stable maximum
charge once, and use it on an isolated planning pass only. No change
to authority, authenticated bytes, disk accounting or reclaim budget.
Confirm against data-only and frozen closed DF46 fixture under P1/P4
load. Reject if manifest read overhead dominates or actual pack
member locality/cold bytes get worse. Distinct from D46-I8's proposal
to omit metadata charge.
