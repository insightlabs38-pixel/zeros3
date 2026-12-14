# LR880: Price a bounded edit overlay over stable multipart order

The previously tested per-bucket sorted vector helps stable scans but
invalidates on every same-bucket membership change. Test a sorted,
immutable base plus at most 32 or 128 changed distinct upload tuples.
Compare to eager exact-revision rebuilding, using real release-tree
keys and their real release membership diffs. Capture per-page merge,
rebuild and pending overlay work. Also exercise same-key continuation,
prefix/group projection and repeated delete/reinsert of one tuple.
This is a deterministic operation census, not native elapsed time or
a proposal to alter the authority or recovery path.
