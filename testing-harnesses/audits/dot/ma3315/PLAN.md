# MA3315: Avoid extra manifests and memo copies during DF100 prune

applyHistoryPrune presently copies every selected manifest SHA
into a temporary slice in a defer, even with no mark memo. With
a memo, it clones the entire memo map even when none of those
manifests are present. Test direct iteration over already-owned
prune rows and no-copy on no intersection as separate changes.
A concurrent memo replacement must still retry the same logical
forget; no cache identity or correctness shortcut for an overlap.

Price nil, irrelevant and overlapping memos on wide simulated
selection lists, verify output membership/cost byte-exact and
exercise a controlled replacement at the no-hit cut. Run the
actual DF100 checkpoint prune under the new path. Do not change
the durable frames, checkpoint trigger or interim error behavior.
