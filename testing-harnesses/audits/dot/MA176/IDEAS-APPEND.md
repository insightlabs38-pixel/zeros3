# Follow-on

LR114: distinguish repeated-root and repeated-page CPU in paged
catalogs. Bound cache memory, re-read and hash every requested
page even on reuse, and verify the portable digest of each snapshot
header independently. Test repeated, interleaved and drifting roots
before changing guarded production behavior.
