# MA2595: replica plan reuses validated source chunk descriptors

A point replica never uses the local SHA-to-offset table. It
also already holds the ordered source descriptors, so do not
copy every entry to syncLocalChunk and then copy it again at
commit. First-occurrence dedup remains exact, including declared
length of duplicates; all-distinct plans borrow the source
slice. Leave local and directory plans untouched. Preserve the
existing empty commit array, commit request, conflict checks,
ordinary replica statistics and dry-run cycle. Go tests cover
stock-equivalent plans at several duplicate densities, empty
objects, metadata, races, and real signed transfer.

All 90 plan arms, real focused replicates and four races passed.
At 8,192 distinct descriptors, median allocated bytes fell from
1.85 MB to 0.86 MB; at 40 distinct in 8,192, from 1.14 MB to
14.6 KiB. First lengths and ordering matched, including duplicate
descriptors. These are plan-level costs, not whole-transfer costs.
The existing dry-run test adjustment changes only the old private
field reference. Validated on the DF86/87 engine, not rebased onto
DF88's later authority pipeline yet.
