# MA3112 · Qualify exact shared history roots during graph marks

The standalone DF94 patch cancels a common immutable history prefix
only when both captures point to the same underlying array, there are
at least 16 rows, and representation-specific UUID hints are not in
use. Original report counts and dirty/read/proof behavior stay intact.
No arbitrary equality guesses, disk changes, or history removals.

Fifteen normal and fifteen race groups passed. Each phase matched
six independent full-scan history/prune marks and the original root
counts, and passed representation and graph-damage regressions.
Both Linux builds and exact reapplication passed. Engine
`4429487a5515d414e5dfd2d7ed79898e8975fd24`. MA3105 measured the
allocation opportunity; this is not a broad wall-time claim.
