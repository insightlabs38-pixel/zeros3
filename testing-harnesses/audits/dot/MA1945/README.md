# MA1945: Qualify explicit buffer ownership and per-target reuse

Supersedes MA1939, independently against pinned DF79. Each
migrator or graph target owns one lookup scratch across all
features, and only the actually borrowed ID array can be returned
from the per-run scratch path. Standalone results never alias it.
No directory policy, merge, storage format or ranking changes.

[MA1944](../MA1944/) measured 16–18 MB down to 0.09–0.13 MB
allocated across three native signatures, with identical lookup
answers. This qualification passed 12 focused and 11 race tests,
including concurrent result ownership, exact scoped planner
candidates and applied use of a prior generation. Both Linux
targets built; arm64 was cross-compiled. Source producer sums
are unchanged and the patch reconstructs with zero fuzz.
