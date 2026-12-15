# Size prune cache-retirement work by the smaller digest side
A prune frame builds a digest map from every kept history
row even if only a few historical versions were removed.
Test building from removed digests when that set is
smaller, with an independent tiny linear alternative.
Keep exact survivor/current references, forced wholesale
fallback on unknown current root, duplicate/order behavior
and zero-tag sentinel. Compare native table holding
0/1/8/256 outbound roots among 64k survivors and dense
opposite controls; force existing actual precise-purge,
shared-root and replay checks through the trial route.
