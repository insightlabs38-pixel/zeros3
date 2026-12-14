# MA3318: Allocate kept history only after a real removal

A prune frame allocates and fills a full survivor slice even if
every named version is already absent. Real replays/retries can
have this shape. Defer the first copy until the first matching
removal, preserve the kept prefix in a new private slice, then
test a reserve lower bound that subtracts distinct requested IDs.
Missing selections must still grow normally. Readers' old lists,
pending changes for repeated frame keys, retained digest overlap,
and identically encoded frames must not change.

Measure isolated locked planning on actual namespace lookups
with small/many retained rows and no-op, sparse or dense removal.
Check histories, removal count and old slice identity; exercise
the genuine DF100 durable prune/checkpoint under the candidate.
Do not claim end-to-end apply or storage savings from planning.
