# MA4766 complete: DF123 atomic descriptor cap control

Pinned DF123/124 engine; stock cache retains all 80 descriptors
after a quiet burst, even at a configured limit of four. The
test-only final-release trim retains exactly four and leaves
active borrowers alone. Real direct reads of those file handles
confirm residency, normally and under race. Limits 0, 1, 4 and
16, final reference and explicit atomic evictions all exercised.

The forward-release control reopened four hot packs; reverse
release retained them. This confirms the earlier tradeoff on a
new owner, not a performance result for signed LIST. MA4772
is a clean atomic-marker candidate plus the actual LIST controls.
